package entity

import (
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/notificationkindenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/notificationstatusenum"
)

// NotificationSettings holds a user's Telegram link and which alerts they want.
type NotificationSettings struct {
	BaseModel
	UserId            string
	TelegramChatId    *int64
	TelegramUsername  *string
	LinkedAt          *time.Time
	LinkCodeHash      *string
	LinkCodeExpiresAt *time.Time
	DailySummary      bool
	SummaryHour       int
	OnApplied         bool
	OnQueue           bool
	OnFailure         bool
	LastSummaryDate   *string
	// OnFollowed: new fitting jobs at followed companies; looked through up to FollowedCheckedAt
	OnFollowed        bool
	FollowedCheckedAt *time.Time `gorm:"<-:false"` // written only by CompanyFollowRepository.Checked
}

// Notification is one outgoing message (a log of what was sent).
type Notification struct {
	BaseModel
	UserId  string
	Channel string
	Kind    notificationkindenum.NotificationKind
	Text    string
	Status  notificationstatusenum.NotificationStatus
	Error   *string
	SentAt  *time.Time
}

// ExtensionToken lets the browser extension call the API; only the SHA-256 hash is stored.
type ExtensionToken struct {
	BaseModel
	UserId     string
	Name       string
	TokenHash  string
	LastUsedAt *time.Time
	ExpiresAt  time.Time
}
