package extension

import "time"

// Settings come from EXTENSION_* env settings.
type Settings struct {
	TokenTTL      time.Duration
	MaxTokens     int
	MaxNameLength int
}

type CreateTokenRequest struct {
	Name string `json:"name" validate:"required,max=60"`
}

type TokenResponse struct {
	Id         string     `json:"id"`
	Name       string     `json:"name"`
	CreatedAt  time.Time  `json:"createdAt"`
	ExpiresAt  time.Time  `json:"expiresAt"`
	LastUsedAt *time.Time `json:"lastUsedAt" extensions:"x-nullable"`
}

// NewTokenResponse includes the token itself; it is shown only once.
type NewTokenResponse struct {
	TokenResponse
	Token string `json:"token"`
}

type MessageResponse struct {
	Message string `json:"message"`
}

type LookupRequest struct {
	URL string `form:"url" validate:"required,max=2000"`
}
