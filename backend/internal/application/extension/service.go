package extension

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/plan"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/featureenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/roleenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/userstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

const (
	tokenPrefix     = "aaext_"
	tokenBytes      = 32
	touchEvery      = time.Minute
	MsgTooMany      = "you can have at most %d extension tokens; revoke one first"
	MsgNameTooLong  = "name is too long"
	MsgTokenGone    = "token not found"
	MsgRevoked      = "token revoked"
	MsgInvalidToken = "invalid or expired extension token" //nolint:gosec // an error message, not a credential
)

// AuthUser is the caller behind an extension token.
type AuthUser struct {
	UserId  string
	Role    roleenum.Role
	TokenId string
}

type ExtensionService interface {
	CreateToken(ctx context.Context, userId string, req CreateTokenRequest) (NewTokenResponse, httperror.AppError)
	ListTokens(ctx context.Context, userId string) ([]TokenResponse, httperror.AppError)
	RevokeToken(ctx context.Context, userId string, id string) (MessageResponse, httperror.AppError)
	// Authenticate checks a Bearer token from the extension.
	Authenticate(ctx context.Context, rawToken string) (AuthUser, httperror.AppError)
}

type extensionService struct {
	repo     repository.Repository
	plans    plan.Gate
	settings Settings
	now      func() time.Time
}

func NewExtensionService(repo repository.Repository, plans plan.Gate, settings Settings) ExtensionService {
	return &extensionService{repo: repo, plans: plans, settings: settings, now: time.Now}
}

// CreateToken returns a new token once; only its SHA-256 hash is stored.
func (s *extensionService) CreateToken(ctx context.Context, userId string, req CreateTokenRequest) (NewTokenResponse, httperror.AppError) {
	name := strings.TrimSpace(req.Name)
	if len(name) > s.settings.MaxNameLength {
		return NewTokenResponse{}, httperror.NewHTTPError(httperror.BAD_REQUEST, MsgNameTooLong)
	}

	if err := s.plans.Need(ctx, userId, featureenum.EXTENSION); err != nil {
		return NewTokenResponse{}, err
	}

	now := s.now()

	count, err := s.repo.ExtensionTokenRepository.CountActive(ctx, userId, now, nil)
	if err != nil {
		return NewTokenResponse{}, err
	}
	if count >= int64(s.settings.MaxTokens) {
		return NewTokenResponse{}, httperror.NewHTTPError(httperror.CONFLICT, fmt.Sprintf(MsgTooMany, s.settings.MaxTokens))
	}

	raw := make([]byte, tokenBytes)
	if _, randErr := rand.Read(raw); randErr != nil {
		return NewTokenResponse{}, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "creating token failed")
	}
	token := tokenPrefix + base64.RawURLEncoding.EncodeToString(raw)

	saved, err := s.repo.ExtensionTokenRepository.Save(ctx, entity.ExtensionToken{
		UserId: userId, Name: name, TokenHash: hashToken(token), ExpiresAt: now.Add(s.settings.TokenTTL),
	}, nil)
	if err != nil {
		return NewTokenResponse{}, err
	}

	logger.GetLogger().InfoCtx(ctx, "user %s created extension token %s", userId, saved.ID)

	return NewTokenResponse{TokenResponse: toResponse(saved), Token: token}, nil
}

func (s *extensionService) ListTokens(ctx context.Context, userId string) ([]TokenResponse, httperror.AppError) {
	tokens, err := s.repo.ExtensionTokenRepository.GetAllByUserId(ctx, userId, nil)
	if err != nil {
		return nil, err
	}

	resp := make([]TokenResponse, 0, len(tokens))
	for _, t := range tokens {
		resp = append(resp, toResponse(t))
	}

	return resp, nil
}

func (s *extensionService) RevokeToken(ctx context.Context, userId string, id string) (MessageResponse, httperror.AppError) {
	deleted, err := s.repo.ExtensionTokenRepository.Delete(ctx, userId, id, nil)
	if err != nil {
		return MessageResponse{}, err
	}
	if !deleted {
		return MessageResponse{}, httperror.NewHTTPError(httperror.NOT_FOUND, MsgTokenGone)
	}

	logger.GetLogger().InfoCtx(ctx, "user %s revoked extension token %s", userId, id)

	return MessageResponse{Message: MsgRevoked}, nil
}

func (s *extensionService) Authenticate(ctx context.Context, rawToken string) (AuthUser, httperror.AppError) {
	invalid := httperror.NewHTTPError(httperror.UNAUTHORIZED, MsgInvalidToken)
	if !strings.HasPrefix(rawToken, tokenPrefix) {
		return AuthUser{}, invalid
	}

	now := s.now()

	token, err := s.repo.ExtensionTokenRepository.GetActiveByHash(ctx, hashToken(rawToken), now, nil)
	if err != nil {
		return AuthUser{}, err
	}
	if token == nil {
		return AuthUser{}, invalid
	}

	user, err := s.repo.UserRepository.GetById(ctx, token.UserId, nil)
	if err != nil {
		return AuthUser{}, err
	}
	if user == nil || user.Status != userstatusenum.ACTIVE {
		return AuthUser{}, invalid
	}

	if token.LastUsedAt == nil || now.Sub(*token.LastUsedAt) > touchEvery {
		if err := s.repo.ExtensionTokenRepository.Touch(ctx, token.ID, now, nil); err != nil {
			return AuthUser{}, err
		}
	}

	return AuthUser{UserId: user.ID, Role: user.Role, TokenId: token.ID}, nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func toResponse(t entity.ExtensionToken) TokenResponse {
	return TokenResponse{Id: t.ID, Name: t.Name, CreatedAt: t.CreatedAt, ExpiresAt: t.ExpiresAt, LastUsedAt: t.LastUsedAt}
}
