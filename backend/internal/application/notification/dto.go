package notification

import (
	"time"
)

// Settings come from TELEGRAM_* and NOTIFY_* env settings.
type Settings struct {
	BotEnabled          bool // APPLY_BOTENABLED: the daily summary talks about the bot only while it is on
	LinkCodeTTL         time.Duration
	SendMaxAttempts     int
	DefaultDailySummary bool
	DefaultSummaryHour  int
	DefaultOnApplied    bool
	DefaultOnQueue      bool
	DefaultOnFailure    bool
	DefaultOnFollowed   bool
	DefaultTimezone     string
	SummaryManualItems  int // top pending Manual apply items in the daily summary
}

type SettingsResponse struct {
	TelegramAvailable bool       `json:"telegramAvailable"`
	TelegramLinked    bool       `json:"telegramLinked"`
	TelegramUsername  *string    `json:"telegramUsername" extensions:"x-nullable"`
	LinkedAt          *time.Time `json:"linkedAt" extensions:"x-nullable"`
	DailySummary      bool       `json:"dailySummary"`
	SummaryHour       int        `json:"summaryHour"`
	OnApplied         bool       `json:"onApplied"`
	OnQueue           bool       `json:"onQueue"`
	OnFailure         bool       `json:"onFailure"`
	OnFollowed        bool       `json:"onFollowed"`
}

// UpdateSettingsRequest changes alert settings; send only what changes.
type UpdateSettingsRequest struct {
	DailySummary *bool `json:"dailySummary,omitempty" extensions:"x-nullable"`
	SummaryHour  *int  `json:"summaryHour,omitempty" validate:"omitempty,gte=0,lte=23" extensions:"x-nullable"`
	OnApplied    *bool `json:"onApplied,omitempty" extensions:"x-nullable"`
	OnQueue      *bool `json:"onQueue,omitempty" extensions:"x-nullable"`
	OnFailure    *bool `json:"onFailure,omitempty" extensions:"x-nullable"`
	OnFollowed   *bool `json:"onFollowed,omitempty" extensions:"x-nullable"`
}

type LinkResponse struct {
	URL       string    `json:"url"`
	ExpiresAt time.Time `json:"expiresAt"`
}

type MessageResponse struct {
	Message string `json:"message"`
}
