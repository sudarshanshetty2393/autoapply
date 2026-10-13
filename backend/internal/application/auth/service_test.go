package auth

import (
	"context"
	"encoding/json"
	"net/url"
	"testing"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/invitestatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/roleenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/userstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/google"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository/repositorytest"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/crypto"
)

type fakeGoogle struct {
	configured bool
	user       google.GoogleUser
	err        httperror.AppError

	gotCode, gotVerifier, gotNonce string
}

func (f *fakeGoogle) IsConfigured() bool { return f.configured }

func (f *fakeGoogle) AuthCodeURL(state string, nonce string, _ string) string {
	return "https://accounts.google.com/o/oauth2/v2/auth?state=" + url.QueryEscape(state) + "&nonce=" + url.QueryEscape(nonce)
}

func (f *fakeGoogle) ExchangeAndVerify(
	_ context.Context, code string, verifier string, nonce string,
) (google.GoogleUser, httperror.AppError) {
	f.gotCode, f.gotVerifier, f.gotNonce = code, verifier, nonce
	return f.user, f.err
}

type testEnv struct {
	svc    *authService
	store  *repositorytest.Store
	google *fakeGoogle
	now    time.Time
}

func newTestEnv(t *testing.T, settings Settings) *testEnv {
	t.Helper()

	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}

	cipher, err := crypto.NewCipher("1:"+key, 1)
	if err != nil {
		t.Fatal(err)
	}

	if settings.SessionTTL == 0 {
		settings.SessionTTL = 30 * 24 * time.Hour
	}

	store := repositorytest.NewStore()
	repo := store.Repository()
	fg := &fakeGoogle{configured: true}

	env := &testEnv{store: store, google: fg, now: time.Date(2026, 10, 3, 9, 0, 0, 0, time.UTC)}

	svc := NewAuthService(repo.UserRepository, repo.InviteRepository, repo.SessionRepository,
		repo.Transactor, fg, cipher, settings).(*authService)
	svc.now = func() time.Time { return env.now }
	env.svc = svc

	return env
}

func (e *testEnv) invite(t *testing.T, email string, role roleenum.Role, status invitestatusenum.InviteStatus) entity.Invite {
	t.Helper()

	invite, err := e.svc.inviteRepo.Save(context.Background(), entity.Invite{Email: email, Role: role, Status: status}, nil)
	if err != nil {
		t.Fatal(err)
	}

	return invite
}

// googleLogin runs StartLogin + CompleteLogin as the browser would.
func (e *testEnv) googleLogin(t *testing.T, user google.GoogleUser) (LoginResult, httperror.AppError) {
	t.Helper()

	e.google.user = user

	start, err := e.svc.StartLogin(context.Background(), "")
	if err != nil {
		t.Fatalf("StartLogin: %+v", err)
	}

	redirect, _ := url.Parse(start.RedirectURL)

	return e.svc.CompleteLogin(context.Background(), CallbackRequest{
		State:       redirect.Query().Get("state"),
		Code:        "one-time-code",
		OAuthCookie: start.OAuthCookie,
		Client:      ClientInfo{UserAgent: "test-agent", IpAddress: "127.0.0.1"},
	})
}

func gUser(email string) google.GoogleUser {
	return google.GoogleUser{Sub: "sub-" + email, Email: email, EmailVerified: true, Name: "Name " + email, Picture: "https://pic/" + email}
}

func wantCode(t *testing.T, err httperror.AppError, code int, message string) {
	t.Helper()

	if err == nil {
		t.Fatalf("expected %d %q, got nil", code, message)
	}

	if err.Code != code || (message != "" && err.Message != message) {
		t.Fatalf("got %d %q, want %d %q", err.Code, err.Message, code, message)
	}
}

func TestGoogleLoginInvitedUser(t *testing.T) {
	env := newTestEnv(t, Settings{})
	env.invite(t, "friend@gmail.com", roleenum.USER, invitestatusenum.PENDING)

	res, err := env.googleLogin(t, gUser("Friend@Gmail.com"))
	if err != nil {
		t.Fatalf("login: %+v", err)
	}

	if res.User.Email != "friend@gmail.com" || res.User.Role != roleenum.USER || res.User.Status != userstatusenum.ACTIVE {
		t.Errorf("user = %+v", res.User)
	}

	if res.User.Name == nil || *res.User.Name != "Name Friend@Gmail.com" {
		t.Errorf("name not copied from google: %v", res.User.Name)
	}

	if !res.ExpiresAt.Equal(env.now.Add(30 * 24 * time.Hour)) {
		t.Errorf("expires at = %v", res.ExpiresAt)
	}

	if env.google.gotCode != "one-time-code" || env.google.gotVerifier == "" || env.google.gotNonce == "" {
		t.Errorf("google exchange got code=%q verifier=%q nonce=%q", env.google.gotCode, env.google.gotVerifier, env.google.gotNonce)
	}

	invite, _ := env.svc.inviteRepo.GetByEmail(context.Background(), "friend@gmail.com", nil)
	if invite.Status != invitestatusenum.ACCEPTED || invite.AcceptedAt == nil {
		t.Errorf("invite = %+v, want ACCEPTED", invite)
	}

	if len(env.store.Sessions) != 1 {
		t.Fatalf("sessions = %d, want 1", len(env.store.Sessions))
	}

	for _, s := range env.store.Sessions {
		if s.TokenHash == res.SessionToken || s.TokenHash != hashToken(res.SessionToken) {
			t.Error("database must store only the token hash")
		}
	}

	authUser, err := env.svc.Authenticate(context.Background(), res.SessionToken)
	if err != nil || authUser.UserId != res.User.Id || authUser.Role != roleenum.USER {
		t.Errorf("Authenticate = %+v, %+v", authUser, err)
	}
}

func TestAdminEmailSignsInAsAdmin(t *testing.T) {
	env := newTestEnv(t, Settings{AdminEmails: []string{" Owner@Gmail.com ", "second@gmail.com"}})

	res, err := env.googleLogin(t, gUser("owner@gmail.com"))
	if err != nil {
		t.Fatalf("admin login: %+v", err)
	}

	if res.User.Role != roleenum.ADMIN {
		t.Errorf("role = %s, want ADMIN", res.User.Role)
	}

	invite, _ := env.svc.inviteRepo.GetByEmail(context.Background(), "owner@gmail.com", nil)
	if invite == nil || invite.Status != invitestatusenum.ACCEPTED || invite.Role != roleenum.ADMIN {
		t.Errorf("admin invite = %+v", invite)
	}

	if res, err := env.googleLogin(t, gUser("second@gmail.com")); err != nil || res.User.Role != roleenum.ADMIN {
		t.Errorf("second admin email = %+v %+v", res.User, err)
	}

	_, err = env.googleLogin(t, gUser("stranger@gmail.com"))
	wantCode(t, err, httperror.FORBIDDEN, "email is not invited")
}

func TestAdminEmailWinsOverExistingAccess(t *testing.T) {
	env := newTestEnv(t, Settings{AdminEmails: []string{"owner@gmail.com"}})

	// demoted, disabled and revoked: the admin email still gets back in as an active admin
	env.invite(t, "owner@gmail.com", roleenum.USER, invitestatusenum.REVOKED)
	if _, err := env.svc.userRepo.Save(context.Background(), entity.User{
		Email: "owner@gmail.com", Role: roleenum.USER, Status: userstatusenum.DISABLED,
	}, nil); err != nil {
		t.Fatal(err)
	}

	res, err := env.googleLogin(t, gUser("owner@gmail.com"))
	if err != nil {
		t.Fatalf("login: %+v", err)
	}
	if res.User.Role != roleenum.ADMIN || res.User.Status != userstatusenum.ACTIVE {
		t.Errorf("user = %+v, want ACTIVE ADMIN", res.User)
	}

	invite, _ := env.svc.inviteRepo.GetByEmail(context.Background(), "owner@gmail.com", nil)
	if invite.Status != invitestatusenum.ACCEPTED || invite.Role != roleenum.ADMIN {
		t.Errorf("invite = %+v", invite)
	}
}

func TestCompleteLoginRejections(t *testing.T) {
	env := newTestEnv(t, Settings{})
	start, _ := env.svc.StartLogin(context.Background(), "")
	redirect, _ := url.Parse(start.RedirectURL)
	state := redirect.Query().Get("state")

	cases := []struct {
		name string
		req  CallbackRequest
		code int
		msg  string
	}{
		{"cancelled at google", CallbackRequest{Error: "access_denied"}, httperror.BAD_REQUEST, "google login was cancelled"},
		{"other google error", CallbackRequest{Error: "server_error"}, httperror.BAD_REQUEST, "google login failed"},
		{"missing cookie", CallbackRequest{State: state, Code: "c"}, httperror.BAD_REQUEST, "login session expired, please start again"},
		{
			"garbage cookie",
			CallbackRequest{State: state, Code: "c", OAuthCookie: "v1:abc"},
			httperror.BAD_REQUEST, "login session expired, please start again",
		},
		{
			"state mismatch",
			CallbackRequest{State: "other", Code: "c", OAuthCookie: start.OAuthCookie},
			httperror.BAD_REQUEST, "invalid login state",
		},
		{"missing code", CallbackRequest{State: state, OAuthCookie: start.OAuthCookie}, httperror.BAD_REQUEST, "invalid login state"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := env.svc.CompleteLogin(context.Background(), tc.req)
			wantCode(t, err, tc.code, tc.msg)
		})
	}

	t.Run("expired state", func(t *testing.T) {
		env.now = env.now.Add(OAuthStateTTL + time.Second)
		_, err := env.svc.CompleteLogin(context.Background(), CallbackRequest{State: state, Code: "c", OAuthCookie: start.OAuthCookie})
		wantCode(t, err, httperror.BAD_REQUEST, "login session expired, please start again")
	})
}

func TestLoginAccessRules(t *testing.T) {
	t.Run("google not configured", func(t *testing.T) {
		env := newTestEnv(t, Settings{})
		env.google.configured = false
		_, err := env.svc.StartLogin(context.Background(), "")
		wantCode(t, err, httperror.SERVICE_UNAVAILABLE, "google login is not configured")
	})

	t.Run("unverified email", func(t *testing.T) {
		env := newTestEnv(t, Settings{})
		env.invite(t, "a@gmail.com", roleenum.USER, invitestatusenum.PENDING)
		u := gUser("a@gmail.com")
		u.EmailVerified = false
		_, err := env.googleLogin(t, u)
		wantCode(t, err, httperror.FORBIDDEN, "google email is not verified")
	})

	t.Run("not invited creates nothing", func(t *testing.T) {
		env := newTestEnv(t, Settings{})
		_, err := env.googleLogin(t, gUser("nobody@gmail.com"))
		wantCode(t, err, httperror.FORBIDDEN, "email is not invited")
		if len(env.store.Users) != 0 || len(env.store.Sessions) != 0 {
			t.Error("refused login must not create a user or session")
		}
	})

	t.Run("revoked invite", func(t *testing.T) {
		env := newTestEnv(t, Settings{})
		env.invite(t, "gone@gmail.com", roleenum.USER, invitestatusenum.REVOKED)
		_, err := env.googleLogin(t, gUser("gone@gmail.com"))
		wantCode(t, err, httperror.FORBIDDEN, "email is not invited")
	})

	t.Run("disabled user", func(t *testing.T) {
		env := newTestEnv(t, Settings{})
		env.invite(t, "off@gmail.com", roleenum.USER, invitestatusenum.ACCEPTED)
		_, _ = env.svc.userRepo.Save(context.Background(),
			entity.User{Email: "off@gmail.com", Role: roleenum.USER, Status: userstatusenum.DISABLED}, nil)
		_, err := env.googleLogin(t, gUser("off@gmail.com"))
		wantCode(t, err, httperror.FORBIDDEN, "account is disabled")
	})

	t.Run("email linked to another google account", func(t *testing.T) {
		env := newTestEnv(t, Settings{})
		env.invite(t, "x@gmail.com", roleenum.USER, invitestatusenum.ACCEPTED)
		other := "different-sub"
		_, _ = env.svc.userRepo.Save(context.Background(),
			entity.User{Email: "x@gmail.com", GoogleSub: &other, Role: roleenum.USER, Status: userstatusenum.ACTIVE}, nil)
		_, err := env.googleLogin(t, gUser("x@gmail.com"))
		wantCode(t, err, httperror.FORBIDDEN, "this email is linked to a different google account")
	})

	t.Run("re-invite restores a disabled user with the new role", func(t *testing.T) {
		env := newTestEnv(t, Settings{})
		env.invite(t, "back@gmail.com", roleenum.ADMIN, invitestatusenum.PENDING)
		_, _ = env.svc.userRepo.Save(context.Background(),
			entity.User{Email: "back@gmail.com", Role: roleenum.USER, Status: userstatusenum.DISABLED}, nil)
		res, err := env.googleLogin(t, gUser("back@gmail.com"))
		if err != nil {
			t.Fatalf("login: %+v", err)
		}
		if res.User.Status != userstatusenum.ACTIVE || res.User.Role != roleenum.ADMIN {
			t.Errorf("user = %+v, want ACTIVE ADMIN", res.User)
		}
	})
}

func TestAuthenticateAndLogout(t *testing.T) {
	env := newTestEnv(t, Settings{})
	env.invite(t, "me@gmail.com", roleenum.USER, invitestatusenum.PENDING)

	res, err := env.googleLogin(t, gUser("me@gmail.com"))
	if err != nil {
		t.Fatalf("login: %+v", err)
	}

	_, err = env.svc.Authenticate(context.Background(), "")
	wantCode(t, err, httperror.UNAUTHORIZED, "login required")

	_, err = env.svc.Authenticate(context.Background(), "not-a-real-token")
	wantCode(t, err, httperror.UNAUTHORIZED, "session expired, please log in again")

	// last_seen_at is only written after LastSeenInterval
	env.now = env.now.Add(time.Minute)
	authUser, err := env.svc.Authenticate(context.Background(), res.SessionToken)
	if err != nil {
		t.Fatal(err)
	}
	if got := env.store.Sessions[authUser.SessionId].LastSeenAt; !got.Equal(env.now.Add(-time.Minute)) {
		t.Errorf("last seen updated too early: %v", got)
	}

	env.now = env.now.Add(LastSeenInterval)
	_, _ = env.svc.Authenticate(context.Background(), res.SessionToken)
	if got := env.store.Sessions[authUser.SessionId].LastSeenAt; !got.Equal(env.now) {
		t.Errorf("last seen = %v, want %v", got, env.now)
	}

	if err := env.svc.Logout(context.Background(), authUser.SessionId); err != nil {
		t.Fatal(err)
	}

	_, err = env.svc.Authenticate(context.Background(), res.SessionToken)
	wantCode(t, err, httperror.UNAUTHORIZED, "session expired, please log in again")
}

func TestSessionExpiryAndDisabledUser(t *testing.T) {
	env := newTestEnv(t, Settings{SessionTTL: time.Hour})
	env.invite(t, "me@gmail.com", roleenum.USER, invitestatusenum.PENDING)

	res, _ := env.googleLogin(t, gUser("me@gmail.com"))

	env.now = env.now.Add(time.Hour + time.Second)
	_, err := env.svc.Authenticate(context.Background(), res.SessionToken)
	wantCode(t, err, httperror.UNAUTHORIZED, "")

	env.now = env.now.Add(-time.Hour)
	user, _ := env.svc.userRepo.GetById(context.Background(), res.User.Id, nil)
	user.Status = userstatusenum.DISABLED
	_, _ = env.svc.userRepo.Save(context.Background(), *user, nil)

	_, err = env.svc.Authenticate(context.Background(), res.SessionToken)
	wantCode(t, err, httperror.UNAUTHORIZED, "")
}

func TestOAuthCookieIsEncrypted(t *testing.T) {
	env := newTestEnv(t, Settings{})

	start, err := env.svc.StartLogin(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}

	var st oauthState
	if json.Unmarshal([]byte(start.OAuthCookie), &st) == nil {
		t.Fatal("oauth cookie must not be readable JSON")
	}

	plain, decErr := env.svc.cipher.Decrypt(start.OAuthCookie)
	if decErr != nil || json.Unmarshal(plain, &st) != nil || st.Verifier == "" {
		t.Fatalf("cookie does not decrypt to oauth state: %v", decErr)
	}
}

func TestSafeNext(t *testing.T) {
	cases := map[string]string{
		"/matches?tab=review": "/matches?tab=review",
		"":                    "/",
		"https://evil.test":   "/",
		"//evil.test":         "/",
		"/\\evil":             "/",
		"matches":             "/",
	}
	for in, want := range cases {
		if got := safeNext(in); got != want {
			t.Errorf("safeNext(%q) = %q, want %q", in, got, want)
		}
	}
}
