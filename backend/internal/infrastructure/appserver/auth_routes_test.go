package appserver

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"

	"github.com/sudarshanshetty2393/autoapply/backend/internal"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/auth"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/google"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository/repositorytest"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/crypto"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/customvalidator"
)

type stubGoogle struct{}

func (stubGoogle) IsConfigured() bool { return true }

func (stubGoogle) AuthCodeURL(state string, _ string, _ string) string {
	return "https://accounts.google.com/o/oauth2/v2/auth?state=" + state
}

// ExchangeAndVerify treats the code as the Google account's email ("fail" fails, like a bad code).
func (stubGoogle) ExchangeAndVerify(_ context.Context, code string, _ string, _ string) (google.GoogleUser, httperror.AppError) {
	if !strings.Contains(code, "@") {
		return google.GoogleUser{}, httperror.NewHTTPError(httperror.UNAUTHORIZED, "google login failed")
	}

	return google.GoogleUser{Sub: "sub-" + strings.ToLower(code), Email: code, EmailVerified: true}, nil
}

func newTestRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	binding.Validator = customvalidator.NewCustomValidator()

	key, _ := crypto.GenerateKey()
	cipher, err := crypto.NewCipher("1:"+key, 1)
	if err != nil {
		t.Fatal(err)
	}

	infra := internal.InfraServices{
		ServiceName:  "AUTOAPPLY",
		GoogleClient: stubGoogle{},
		Cipher:       cipher,
		AuthSettings: auth.Settings{
			SessionTTL:   30 * 24 * time.Hour,
			CookieSecure: true,
			WebBaseURL:   "http://localhost:5173",
			AdminEmails:  []string{"owner@gmail.com"},
		},
	}

	r := gin.New()
	LoadRoutes(r, internal.NewServices(repositorytest.NewStore().Repository(), infra))

	return r
}

type call struct {
	method, path, body, cookie string
}

const invitesPath = "/api/v1/admin/invites"

func do(t *testing.T, r *gin.Engine, c call) (*httptest.ResponseRecorder, map[string]interface{}) {
	t.Helper()

	var body *strings.Reader
	if c.body != "" {
		body = strings.NewReader(c.body)
	} else {
		body = strings.NewReader("")
	}

	req := httptest.NewRequestWithContext(t.Context(), c.method, c.path, body)
	if c.body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.cookie != "" {
		req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: c.cookie})
	}

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var out map[string]interface{}
	if strings.HasPrefix(strings.TrimSpace(w.Body.String()), "{") {
		_ = json.Unmarshal(w.Body.Bytes(), &out)
	}

	return w, out
}

func sessionCookie(t *testing.T, w *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()

	for _, c := range w.Result().Cookies() {
		if c.Name == auth.SessionCookieName {
			return c
		}
	}

	t.Fatalf("no %s cookie in response", auth.SessionCookieName)

	return nil
}

// googleLogin signs in as a browser would: /login sets the state cookie and sends the browser to Google,
// Google sends it back to /callback with a code. It returns the callback's response.
func googleLogin(t *testing.T, r *gin.Engine, email string) *httptest.ResponseRecorder {
	t.Helper()

	start, _ := do(t, r, call{method: http.MethodGet, path: "/api/v1/auth/login"})
	location, err := url.Parse(start.Header().Get("Location"))
	if err != nil || start.Code != http.StatusFound {
		t.Fatalf("login = %d %q", start.Code, start.Header().Get("Location"))
	}

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/auth/callback?code="+url.QueryEscape(email)+
		"&state="+url.QueryEscape(location.Query().Get("state")), nil)
	for _, c := range start.Result().Cookies() {
		if c.Name == auth.OAuthCookieName {
			req.AddCookie(c)
		}
	}

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	return w
}

// loginError is the reason a refused login shows on the app's login page ("" when it worked).
func loginError(w *httptest.ResponseRecorder) string {
	location, _ := url.Parse(w.Header().Get("Location"))
	return location.Query().Get("error")
}

func expect(t *testing.T, w *httptest.ResponseRecorder, body map[string]interface{}, status int, message string) {
	t.Helper()

	if w.Code != status {
		t.Fatalf("status = %d, want %d; body %s", w.Code, status, w.Body.String())
	}

	if message != "" && body["message"] != message {
		t.Fatalf("message = %v, want %q", body["message"], message)
	}
}

func TestAuthAndAdminFlowOverHTTP(t *testing.T) {
	r := newTestRouter(t)

	// 1. the admin email (AUTH_ADMINEMAILS) signs in with Google and lands in the app
	w := googleLogin(t, r, "Owner@Gmail.com")
	if w.Code != http.StatusFound || w.Header().Get("Location") != "http://localhost:5173/" {
		t.Fatalf("callback = %d %q", w.Code, w.Header().Get("Location"))
	}
	adminCookie := sessionCookie(t, w)

	if !adminCookie.HttpOnly || !adminCookie.Secure || adminCookie.SameSite != http.SameSiteLaxMode ||
		adminCookie.Path != "/" || adminCookie.MaxAge != 30*24*3600 {
		t.Errorf("session cookie flags = %+v", adminCookie)
	}

	admin := adminCookie.Value

	w, body := do(t, r, call{method: http.MethodGet, path: "/api/v1/auth/me", cookie: admin})
	expect(t, w, body, http.StatusOK, "")
	if body["role"] != "ADMIN" || body["email"] != "owner@gmail.com" {
		t.Errorf("/me = %v", body)
	}

	// 2. no cookie
	w, body = do(t, r, call{method: http.MethodGet, path: "/api/v1/auth/me"})
	expect(t, w, body, http.StatusUnauthorized, "login required")
	if body["errorCode"] != "UNAUTHORIZED" {
		t.Errorf("errorCode = %v", body["errorCode"])
	}

	// 3. admin invites a friend; validation and duplicate checks
	w, body = do(t, r, call{method: http.MethodPost, path: invitesPath, cookie: admin, body: `{"email":"nope","role":"USER"}`})
	expect(t, w, body, http.StatusBadRequest, "email must be a valid email")

	w, body = do(t, r, call{method: http.MethodPost, path: invitesPath, cookie: admin, body: `{"email":"friend@gmail.com","role":"BOSS"}`})
	expect(t, w, body, http.StatusBadRequest, "role must be one of the allowed values")

	w, body = do(t, r, call{method: http.MethodPost, path: invitesPath, cookie: admin, body: `{"email":"friend@gmail.com","role":"USER"}`})
	expect(t, w, body, http.StatusOK, "")
	inviteId, _ := body["id"].(string)
	if body["status"] != "PENDING" {
		t.Errorf("invite = %v", body)
	}

	w, body = do(t, r, call{method: http.MethodPost, path: invitesPath, cookie: admin, body: `{"email":"FRIEND@gmail.com","role":"USER"}`})
	expect(t, w, body, http.StatusConflict, "email is already invited")

	// 4. stranger refused, friend logs in as USER and cannot use admin APIs
	if reason := loginError(googleLogin(t, r, "stranger@gmail.com")); reason != "not_invited" {
		t.Errorf("stranger login reason = %q, want not_invited", reason)
	}

	w = googleLogin(t, r, "friend@gmail.com")
	friend := sessionCookie(t, w).Value
	w, body = do(t, r, call{method: http.MethodGet, path: "/api/v1/auth/me", cookie: friend})
	expect(t, w, body, http.StatusOK, "")
	if body["role"] != "USER" {
		t.Errorf("friend role = %v", body["role"])
	}

	w, body = do(t, r, call{method: http.MethodGet, path: "/api/v1/admin/users", cookie: friend})
	expect(t, w, body, http.StatusForbidden, "admin access required")

	// 5. admin lists users and invites
	w, _ = do(t, r, call{method: http.MethodGet, path: "/api/v1/admin/users", cookie: admin})
	var users []map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &users)
	if w.Code != http.StatusOK || len(users) != 2 {
		t.Fatalf("users = %d %s", w.Code, w.Body.String())
	}

	w, _ = do(t, r, call{method: http.MethodGet, path: "/api/v1/admin/invites?status=ACCEPTED", cookie: admin})
	var invites []map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &invites)
	if w.Code != http.StatusOK || len(invites) != 2 {
		t.Fatalf("accepted invites = %d %s", w.Code, w.Body.String())
	}

	w, body = do(t, r, call{method: http.MethodGet, path: "/api/v1/admin/invites?status=MAYBE", cookie: admin})
	expect(t, w, body, http.StatusBadRequest, "status must be one of the allowed values")

	// 6. revoking the friend's invite logs them out immediately
	w, body = do(t, r, call{method: http.MethodDelete, path: "/api/v1/admin/invites/" + inviteId, cookie: admin})
	expect(t, w, body, http.StatusOK, "")

	w, body = do(t, r, call{method: http.MethodGet, path: "/api/v1/auth/me", cookie: friend})
	expect(t, w, body, http.StatusUnauthorized, "session expired, please log in again")

	// 7. last-admin protection over HTTP
	adminId, _ := users[0]["id"].(string)
	if users[0]["email"] != "owner@gmail.com" {
		adminId, _ = users[1]["id"].(string)
	}
	rolePath := "/api/v1/admin/users/" + adminId + "/role"
	w, body = do(t, r, call{method: http.MethodPost, path: rolePath, cookie: admin, body: `{"role":"USER"}`})
	expect(t, w, body, http.StatusConflict, "cannot remove the last admin")

	// 8. logout clears the cookie and ends the session
	w, body = do(t, r, call{method: http.MethodPost, path: "/api/v1/auth/logout", cookie: admin})
	expect(t, w, body, http.StatusOK, "")
	if c := sessionCookie(t, w); c.MaxAge >= 0 || c.Value != "" {
		t.Errorf("logout cookie = %+v, want cleared", c)
	}

	w, body = do(t, r, call{method: http.MethodGet, path: "/api/v1/auth/me", cookie: admin})
	expect(t, w, body, http.StatusUnauthorized, "")
}

func TestLoginRedirectsToGoogle(t *testing.T) {
	r := newTestRouter(t)

	w, _ := do(t, r, call{method: http.MethodGet, path: "/api/v1/auth/login"})
	if w.Code != http.StatusFound || !strings.HasPrefix(w.Header().Get("Location"), "https://accounts.google.com/") {
		t.Fatalf("login = %d %s", w.Code, w.Header().Get("Location"))
	}

	var oauthCookie *http.Cookie
	for _, c := range w.Result().Cookies() {
		if c.Name == auth.OAuthCookieName {
			oauthCookie = c
		}
	}

	if oauthCookie == nil || !oauthCookie.HttpOnly || oauthCookie.Path != auth.OAuthCookiePath || oauthCookie.MaxAge != 600 {
		t.Errorf("oauth cookie = %+v", oauthCookie)
	}

	// a failed callback sends the browser back to the app's login page with a reason
	w, _ = do(t, r, call{method: http.MethodGet, path: "/api/v1/auth/callback?state=x&code=y"})
	if w.Code != http.StatusFound || w.Header().Get("Location") != "http://localhost:5173/login?error=expired" {
		t.Fatalf("callback = %d %q", w.Code, w.Header().Get("Location"))
	}

	w, _ = do(t, r, call{method: http.MethodGet, path: "/api/v1/auth/callback?error=access_denied"})
	if w.Header().Get("Location") != "http://localhost:5173/login?error=cancelled" {
		t.Fatalf("cancelled login redirects to %q", w.Header().Get("Location"))
	}
}

func TestDevLoginIsGone(t *testing.T) {
	r := newTestRouter(t)

	w, _ := do(t, r, call{method: http.MethodPost, path: "/api/v1/auth/dev-login", body: `{"email":"owner@gmail.com"}`})
	if w.Code != http.StatusNotFound {
		t.Fatalf("dev-login = %d, want 404", w.Code)
	}

	w, body := do(t, r, call{method: http.MethodGet, path: "/api/v1/auth/config"})
	if _, ok := body["devLogin"]; ok || w.Code != http.StatusOK {
		t.Errorf("config = %d %v", w.Code, body)
	}
}
