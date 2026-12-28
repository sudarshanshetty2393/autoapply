package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"strings"
	"time"

	"golang.org/x/oauth2"
	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/common"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/invitestatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/roleenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/userstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/google"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/crypto"
)

type AuthService interface {
	StartLogin(ctx context.Context, next string) (StartLoginResult, httperror.AppError)
	Config() ConfigResponse
	CompleteLogin(ctx context.Context, req CallbackRequest) (LoginResult, httperror.AppError)
	Authenticate(ctx context.Context, sessionToken string) (AuthUser, httperror.AppError)
	Logout(ctx context.Context, sessionId string) httperror.AppError
	GetMe(ctx context.Context, userId string) (UserResponse, httperror.AppError)
}

type authService struct {
	userRepo     repository.UserRepository
	inviteRepo   repository.InviteRepository
	sessionRepo  repository.SessionRepository
	transactor   repository.Transactor
	googleClient google.GoogleClient
	cipher       *crypto.Cipher
	settings     Settings
	now          func() time.Time
}

func NewAuthService(
	userRepo repository.UserRepository,
	inviteRepo repository.InviteRepository,
	sessionRepo repository.SessionRepository,
	transactor repository.Transactor,
	googleClient google.GoogleClient,
	cipher *crypto.Cipher,
	settings Settings,
) AuthService {
	return &authService{
		userRepo:     userRepo,
		inviteRepo:   inviteRepo,
		sessionRepo:  sessionRepo,
		transactor:   transactor,
		googleClient: googleClient,
		cipher:       cipher,
		settings:     settings,
		now:          time.Now,
	}
}

// StartLogin creates state, nonce and a PKCE verifier, seals them into the
// aa_oauth cookie value and returns Google's consent URL.
func (s *authService) StartLogin(ctx context.Context, next string) (StartLoginResult, httperror.AppError) {
	log := logger.GetLogger()

	if !s.googleClient.IsConfigured() {
		return StartLoginResult{}, httperror.NewHTTPError(httperror.SERVICE_UNAVAILABLE, "google login is not configured")
	}

	st := oauthState{
		State:    rand.Text(),
		Nonce:    rand.Text(),
		Verifier: oauth2.GenerateVerifier(),
		IssuedAt: s.now().Unix(),
		Next:     safeNext(next),
	}

	payload, err := json.Marshal(st)
	if err != nil {
		log.ErrorCtx(ctx, "encoding oauth state failed: %v", err)
		return StartLoginResult{}, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "starting login failed")
	}

	cookie, err := s.cipher.Encrypt(payload)
	if err != nil {
		log.ErrorCtx(ctx, "encrypting oauth state failed: %v", err)
		return StartLoginResult{}, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "starting login failed")
	}

	return StartLoginResult{
		RedirectURL: s.googleClient.AuthCodeURL(st.State, st.Nonce, st.Verifier),
		OAuthCookie: cookie,
	}, nil
}

// CompleteLogin handles Google's redirect: checks state, verifies the Google
// identity, then runs the invite check and creates the session.
func (s *authService) CompleteLogin(ctx context.Context, req CallbackRequest) (LoginResult, httperror.AppError) {
	log := logger.GetLogger()

	if req.Error != "" {
		log.InfoCtx(ctx, "google returned login error %q", req.Error)
		if req.Error == googleAccessDenied {
			return LoginResult{}, httperror.NewHTTPError(httperror.BAD_REQUEST, MsgLoginCancelled)
		}
		return LoginResult{}, httperror.NewHTTPError(httperror.BAD_REQUEST, MsgLoginFailed)
	}

	st, err := s.readOAuthState(req.OAuthCookie)
	if err != nil {
		return LoginResult{}, err
	}

	if req.State == "" || subtle.ConstantTimeCompare([]byte(st.State), []byte(req.State)) != 1 || req.Code == "" {
		log.WarnCtx(ctx, "oauth callback state mismatch or missing code")
		return LoginResult{}, httperror.NewHTTPError(httperror.BAD_REQUEST, MsgInvalidState)
	}

	googleUser, err := s.googleClient.ExchangeAndVerify(ctx, req.Code, st.Verifier, st.Nonce)
	if err != nil {
		return LoginResult{}, err
	}

	if !googleUser.EmailVerified {
		return LoginResult{}, httperror.NewHTTPError(httperror.FORBIDDEN, MsgEmailUnverified)
	}

	result, err := s.login(ctx, googleUser.Email, &googleUser, req.Client)
	result.Next = st.Next

	return result, err
}

// Config tells the login page which sign-in options this server offers.
func (s *authService) Config() ConfigResponse {
	return ConfigResponse{GoogleEnabled: s.googleClient.IsConfigured()}
}

// safeNext keeps only a path inside the web app ("/matches?tab=review"), never another site.
func safeNext(next string) string {
	if !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") || strings.ContainsAny(next, "\\\r\n") || len(next) > maxNextLength {
		return "/"
	}

	return next
}

// Authenticate resolves a session cookie to the caller. Runs on every protected request.
func (s *authService) Authenticate(ctx context.Context, sessionToken string) (AuthUser, httperror.AppError) {
	if sessionToken == "" {
		return AuthUser{}, httperror.NewHTTPError(httperror.UNAUTHORIZED, "login required")
	}

	now := s.now()

	session, err := s.sessionRepo.GetActiveByTokenHash(ctx, hashToken(sessionToken), now, nil)
	if err != nil {
		return AuthUser{}, err
	}

	if session == nil || session.User == nil || session.User.Status != userstatusenum.ACTIVE {
		return AuthUser{}, httperror.NewHTTPError(httperror.UNAUTHORIZED, "session expired, please log in again")
	}

	if now.Sub(session.LastSeenAt) > LastSeenInterval {
		if err := s.sessionRepo.UpdateLastSeen(ctx, session.ID, now, nil); err != nil {
			logger.GetLogger().WarnCtx(ctx, "updating last seen for session %s failed: %s", session.ID, err.Message)
		}
	}

	return AuthUser{
		UserId:    session.UserId,
		Role:      session.User.Role,
		SessionId: session.ID,
	}, nil
}

func (s *authService) Logout(ctx context.Context, sessionId string) httperror.AppError {
	logger.GetLogger().InfoCtx(ctx, "logging out session %s", sessionId)

	return s.sessionRepo.Revoke(ctx, sessionId, s.now(), nil)
}

func (s *authService) GetMe(ctx context.Context, userId string) (UserResponse, httperror.AppError) {
	user, err := s.userRepo.GetById(ctx, userId, nil)
	if err != nil {
		return UserResponse{}, err
	}

	if user == nil {
		return UserResponse{}, httperror.NewHTTPError(httperror.NOT_FOUND, "user not found")
	}

	return s.toUserResponse(*user), nil
}

// login runs the access check, user upsert, invite acceptance and session
// creation in one transaction.
func (s *authService) login(
	ctx context.Context, email string, googleUser *google.GoogleUser, client ClientInfo,
) (LoginResult, httperror.AppError) {
	log := logger.GetLogger()

	email = common.NormalizeEmail(email)
	now := s.now()
	token, tokenHash := newSessionToken()

	var result LoginResult

	err := s.transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
		user, err := s.findUser(ctx, email, googleUser, tx)
		if err != nil {
			return err
		}

		invite, err := s.checkAccess(ctx, email, user, tx)
		if err != nil {
			return err
		}

		savedUser, err := s.upsertUser(ctx, email, googleUser, user, invite, now, tx)
		if err != nil {
			return err
		}

		if err := s.acceptInvite(ctx, invite, now, tx); err != nil {
			return err
		}

		session, err := s.sessionRepo.Save(ctx, entity.Session{
			UserId:     savedUser.ID,
			TokenHash:  tokenHash,
			UserAgent:  optionalString(client.UserAgent),
			IpAddress:  optionalString(client.IpAddress),
			ExpiresAt:  now.Add(s.settings.SessionTTL),
			LastSeenAt: now,
		}, tx)
		if err != nil {
			return err
		}

		result = LoginResult{
			SessionToken: token,
			ExpiresAt:    session.ExpiresAt,
			User:         s.toUserResponse(savedUser),
		}

		return nil
	})
	if err != nil {
		log.InfoCtx(ctx, "login refused for %s: %s", email, err.Message)
		return LoginResult{}, err
	}

	log.InfoCtx(ctx, "user %s logged in as %s", result.User.Id, result.User.Role)

	return result, nil
}

// findUser looks a user up by Google subject first, then by email.
func (s *authService) findUser(
	ctx context.Context, email string, googleUser *google.GoogleUser, tx *gorm.DB,
) (*entity.User, httperror.AppError) {
	if googleUser != nil {
		user, err := s.userRepo.GetByGoogleSub(ctx, googleUser.Sub, tx)
		if err != nil || user != nil {
			return user, err
		}
	}

	user, err := s.userRepo.GetByEmail(ctx, email, tx)
	if err != nil {
		return nil, err
	}

	if user != nil && googleUser != nil && user.GoogleSub != nil && *user.GoogleSub != googleUser.Sub {
		return nil, httperror.NewHTTPError(httperror.FORBIDDEN, MsgOtherGoogleAccount)
	}

	return user, nil
}

// checkAccess returns the invite that allows this login. An admin email (AUTH_ADMINEMAILS) always gets in:
// its invite is created, or restored and made ADMIN.
func (s *authService) checkAccess(
	ctx context.Context, email string, user *entity.User, tx *gorm.DB,
) (entity.Invite, httperror.AppError) {
	invite, err := s.inviteRepo.GetByEmail(ctx, email, tx)
	if err != nil {
		return entity.Invite{}, err
	}

	if s.isAdminEmail(email) {
		return s.adminInvite(ctx, email, invite, tx)
	}

	switch {
	case invite != nil && invite.Status == invitestatusenum.REVOKED:
		return entity.Invite{}, httperror.NewHTTPError(httperror.FORBIDDEN, MsgNotInvited)
	case invite != nil:
		if user != nil && user.Status == userstatusenum.DISABLED && invite.Status == invitestatusenum.ACCEPTED {
			return entity.Invite{}, httperror.NewHTTPError(httperror.FORBIDDEN, MsgAccountDisabled)
		}
		return *invite, nil
	default:
		return entity.Invite{}, httperror.NewHTTPError(httperror.FORBIDDEN, MsgNotInvited)
	}
}

func (s *authService) adminInvite(
	ctx context.Context, email string, invite *entity.Invite, tx *gorm.DB,
) (entity.Invite, httperror.AppError) {
	if invite == nil {
		logger.GetLogger().InfoCtx(ctx, "creating admin invite for %s (AUTH_ADMINEMAILS)", email)
		return s.inviteRepo.Save(ctx, entity.Invite{Email: email, Role: roleenum.ADMIN, Status: invitestatusenum.PENDING}, tx)
	}

	if invite.Role == roleenum.ADMIN && invite.Status != invitestatusenum.REVOKED {
		return *invite, nil
	}

	invite.Role = roleenum.ADMIN
	if invite.Status == invitestatusenum.REVOKED {
		invite.Status = invitestatusenum.PENDING
	}

	return s.inviteRepo.Save(ctx, *invite, tx)
}

func (s *authService) upsertUser(
	ctx context.Context, email string, googleUser *google.GoogleUser, user *entity.User,
	invite entity.Invite, now time.Time, tx *gorm.DB,
) (entity.User, httperror.AppError) {
	if user == nil {
		user = &entity.User{
			Email:  email,
			Role:   invite.Role,
			Status: userstatusenum.ACTIVE,
		}
	} else if invite.Status == invitestatusenum.PENDING {
		// re-invited after a revoke: restore access with the invited role
		user.Status = userstatusenum.ACTIVE
		user.Role = invite.Role
	}

	if googleUser != nil {
		user.GoogleSub = &googleUser.Sub
		if googleUser.Name != "" {
			user.Name = &googleUser.Name
		}
		if googleUser.Picture != "" {
			user.AvatarURL = &googleUser.Picture
		}
	}

	if s.isAdminEmail(email) {
		user.Role, user.Status = roleenum.ADMIN, userstatusenum.ACTIVE
	}

	user.LastLoginAt = &now

	return s.userRepo.Save(ctx, *user, tx)
}

func (s *authService) acceptInvite(ctx context.Context, invite entity.Invite, now time.Time, tx *gorm.DB) httperror.AppError {
	if invite.Status != invitestatusenum.PENDING {
		return nil
	}

	invite.Status = invitestatusenum.ACCEPTED
	invite.AcceptedAt = &now

	_, err := s.inviteRepo.Save(ctx, invite, tx)

	return err
}

func (s *authService) isAdminEmail(email string) bool {
	for _, admin := range s.settings.AdminEmails {
		if a := common.NormalizeEmail(admin); a != "" && a == email {
			return true
		}
	}

	return false
}

func (s *authService) readOAuthState(cookie string) (oauthState, httperror.AppError) {
	expired := httperror.NewHTTPError(httperror.BAD_REQUEST, MsgLoginExpired)

	if cookie == "" {
		return oauthState{}, expired
	}

	payload, err := s.cipher.Decrypt(cookie)
	if err != nil {
		return oauthState{}, expired
	}

	var st oauthState
	if err := json.Unmarshal(payload, &st); err != nil {
		return oauthState{}, expired
	}

	if s.now().Sub(time.Unix(st.IssuedAt, 0)) > OAuthStateTTL {
		return oauthState{}, expired
	}

	return st, nil
}

func (s *authService) toUserResponse(user entity.User) UserResponse {
	return UserResponse{
		Id:          user.ID,
		Email:       user.Email,
		Name:        user.Name,
		AvatarURL:   user.AvatarURL,
		Role:        user.Role,
		Status:      user.Status,
		LastLoginAt: user.LastLoginAt,
		BotEnabled:  s.settings.BotEnabled,
	}
}

// newSessionToken returns the raw token for the cookie and its SHA-256 hash for the database.
func newSessionToken() (string, string) {
	raw := make([]byte, SessionTokenBytes)
	_, _ = rand.Read(raw) // crypto/rand.Read never returns an error

	token := base64.RawURLEncoding.EncodeToString(raw)

	return token, hashToken(token)
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func optionalString(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}

	return &value
}
