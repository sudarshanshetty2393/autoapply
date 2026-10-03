package entity

import "time"

// Session is one logged-in device. TokenHash is the SHA-256 of the cookie value;
// the raw token is never stored.
type Session struct {
	BaseModel
	UserId     string
	TokenHash  string
	UserAgent  *string
	IpAddress  *string
	ExpiresAt  time.Time
	LastSeenAt time.Time
	RevokedAt  *time.Time
	User       *User `gorm:"foreignKey:UserId"`
}
