package auth

import (
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/roleenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/userstatusenum"
)

// Settings are the auth options from config that the service and controller need.
type Settings struct {
	SessionTTL   time.Duration
	CookieSecure bool
	WebBaseURL   string
	AdminEmails  []string // Google accounts that always sign in as ADMIN (AUTH_ADMINEMAILS)
	BotEnabled   bool     // APPLY_BOTENABLED, told to the web app with the signed-in user
}

type ClientInfo struct {
	UserAgent string
	IpAddress string
}

type StartLoginResult struct {
	RedirectURL string
	OAuthCookie string
}

type CallbackRequest struct {
	State       string
	Code        string
	Error       string
	OAuthCookie string
	Client      ClientInfo
}

type LoginResult struct {
	SessionToken string
	ExpiresAt    time.Time
	User         UserResponse
	Next         string
}

// ConfigResponse lists the sign-in options for the login page.
type ConfigResponse struct {
	GoogleEnabled bool `json:"googleEnabled"`
}

// AuthUser is the authenticated caller, placed in the request context by the middleware.
type AuthUser struct {
	UserId    string
	Role      roleenum.Role
	SessionId string
}

type UserResponse struct {
	Id          string                    `json:"id"`
	Email       string                    `json:"email"`
	Name        *string                   `json:"name" extensions:"x-nullable"`
	AvatarURL   *string                   `json:"avatarUrl" extensions:"x-nullable"`
	Role        roleenum.Role             `json:"role"`
	Status      userstatusenum.UserStatus `json:"status"`
	LastLoginAt *time.Time                `json:"lastLoginAt" extensions:"x-nullable"`
	// BotEnabled: this server's bot fills forms by itself; while false the web app hides everything of the bot's
	BotEnabled bool `json:"botEnabled"`
}

type MessageResponse struct {
	Message string `json:"message"`
}

// oauthState travels in the encrypted aa_oauth cookie between /login and /callback.
type oauthState struct {
	State    string `json:"s"`
	Nonce    string `json:"n"`
	Verifier string `json:"v"`
	IssuedAt int64  `json:"t"`
	Next     string `json:"x,omitempty"`
}
