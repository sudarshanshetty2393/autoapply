package google

import (
	"context"
	"sync"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
	googleoauth "golang.org/x/oauth2/google"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/config"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

type GoogleClient interface {
	IsConfigured() bool
	AuthCodeURL(state string, nonce string, codeVerifier string) string
	ExchangeAndVerify(ctx context.Context, code string, codeVerifier string, nonce string) (GoogleUser, httperror.AppError)
}

type googleClient struct {
	oauthConfig *oauth2.Config
	issuerURL   string

	verifierMu sync.Mutex
	verifier   *oidc.IDTokenVerifier
}

// NewGoogleClient signs in with Google. issuerURL is Google's, or on local the end-to-end tests' stand-in,
// which serves Google's paths on its own host.
func NewGoogleClient(cfg config.GoogleConfig, issuerURL string) GoogleClient {
	endpoint := googleoauth.Endpoint
	if issuerURL != config.GoogleIssuer {
		endpoint = oauth2.Endpoint{AuthURL: issuerURL + "/o/oauth2/auth", TokenURL: issuerURL + "/token"}
	}

	return &googleClient{
		oauthConfig: &oauth2.Config{
			ClientID:     cfg.ClientId,
			ClientSecret: cfg.ClientSecret,
			RedirectURL:  cfg.RedirectURL,
			Endpoint:     endpoint,
			Scopes:       []string{oidc.ScopeOpenID, "email", "profile"},
		},
		issuerURL: issuerURL,
	}
}

func (g *googleClient) IsConfigured() bool {
	return g.oauthConfig.ClientID != "" && g.oauthConfig.ClientSecret != ""
}

// AuthCodeURL builds the Google consent URL with state, nonce and a PKCE (S256) challenge.
func (g *googleClient) AuthCodeURL(state string, nonce string, codeVerifier string) string {
	return g.oauthConfig.AuthCodeURL(state,
		oauth2.SetAuthURLParam("nonce", nonce),
		oauth2.SetAuthURLParam("prompt", "select_account"),
		oauth2.S256ChallengeOption(codeVerifier),
	)
}

// ExchangeAndVerify swaps the one-time code for tokens and verifies the ID token:
// signature, audience, issuer, expiry and nonce. Google's access token is not kept.
func (g *googleClient) ExchangeAndVerify(
	ctx context.Context, code string, codeVerifier string, nonce string,
) (GoogleUser, httperror.AppError) {
	log := logger.GetLogger()

	verifier, err := g.getVerifier(ctx)
	if err != nil {
		log.ErrorCtx(ctx, "loading google oidc configuration failed: %v", err)
		return GoogleUser{}, httperror.NewHTTPError(httperror.BAD_GATEWAY, "google login is unavailable, try again")
	}

	token, err := g.oauthConfig.Exchange(ctx, code, oauth2.VerifierOption(codeVerifier))
	if err != nil {
		log.ErrorCtx(ctx, "google code exchange failed: %v", err)
		return GoogleUser{}, httperror.NewHTTPError(httperror.UNAUTHORIZED, "google login failed")
	}

	rawIdToken, ok := token.Extra("id_token").(string)
	if !ok || rawIdToken == "" {
		log.ErrorCtx(ctx, "google token response has no id_token")
		return GoogleUser{}, httperror.NewHTTPError(httperror.UNAUTHORIZED, "google login failed")
	}

	idToken, err := verifier.Verify(ctx, rawIdToken)
	if err != nil {
		log.ErrorCtx(ctx, "google id token verification failed: %v", err)
		return GoogleUser{}, httperror.NewHTTPError(httperror.UNAUTHORIZED, "invalid google token")
	}

	if idToken.Nonce != nonce {
		log.ErrorCtx(ctx, "google id token nonce mismatch")
		return GoogleUser{}, httperror.NewHTTPError(httperror.UNAUTHORIZED, "invalid google token")
	}

	var claims idTokenClaims
	if err := idToken.Claims(&claims); err != nil {
		log.ErrorCtx(ctx, "reading google id token claims failed: %v", err)
		return GoogleUser{}, httperror.NewHTTPError(httperror.UNAUTHORIZED, "invalid google token")
	}

	return GoogleUser{
		Sub:           idToken.Subject,
		Email:         claims.Email,
		EmailVerified: claims.EmailVerified,
		Name:          claims.Name,
		Picture:       claims.Picture,
	}, nil
}

// getVerifier fetches Google's OIDC discovery document on first login (so the
// server starts without network access to Google). Only success is cached, so a
// temporary network error is retried on the next login.
func (g *googleClient) getVerifier(ctx context.Context) (*oidc.IDTokenVerifier, error) {
	g.verifierMu.Lock()
	defer g.verifierMu.Unlock()

	if g.verifier != nil {
		return g.verifier, nil
	}

	provider, err := oidc.NewProvider(context.WithoutCancel(ctx), g.issuerURL)
	if err != nil {
		return nil, err
	}

	g.verifier = provider.Verifier(&oidc.Config{ClientID: g.oauthConfig.ClientID})

	return g.verifier, nil
}
