package auth

import "time"

const (
	SessionCookieName = "aa_session"
	OAuthCookieName   = "aa_oauth"
	OAuthCookiePath   = "/api/v1/auth"

	// OAuthStateTTL is how long a user has to finish the Google login screen.
	OAuthStateTTL = 10 * time.Minute

	// SessionTokenBytes is the random size of a session token (256 bits).
	SessionTokenBytes = 32

	// LastSeenInterval limits last_seen_at writes to one per session per interval.
	LastSeenInterval = 5 * time.Minute

	googleAccessDenied = "access_denied"
	maxNextLength      = 512
)

// Login errors. The callback redirects to the web app's /login?error=<reason> for these.
const (
	MsgLoginCancelled     = "google login was cancelled"
	MsgLoginFailed        = "google login failed"
	MsgInvalidState       = "invalid login state"
	MsgEmailUnverified    = "google email is not verified"
	MsgOtherGoogleAccount = "this email is linked to a different google account"
	MsgNotInvited         = "email is not invited"
	MsgAccountDisabled    = "account is disabled"
	MsgLoginExpired       = "login session expired, please start again"
)

// loginErrorReasons maps a login error to the short reason the login page explains.
var loginErrorReasons = map[string]string{
	MsgLoginCancelled:     "cancelled",
	MsgLoginFailed:        "failed",
	MsgInvalidState:       "expired",
	MsgLoginExpired:       "expired",
	MsgEmailUnverified:    "unverified",
	MsgOtherGoogleAccount: "other_account",
	MsgNotInvited:         "not_invited",
	MsgAccountDisabled:    "disabled",
}
