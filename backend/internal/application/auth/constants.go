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
)
