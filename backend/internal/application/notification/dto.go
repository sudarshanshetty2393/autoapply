package notification

import (
	"time"
)

// Settings come from TELEGRAM_* and NOTIFY_* env settings.
type Settings struct {
	LinkCodeTTL         time.Duration
	SendMaxAttempts     int
	DefaultDailySummary bool
	DefaultSummaryHour  int
	DefaultOnApplied    bool
	DefaultOnQueue      bool
	DefaultOnFailure    bool
	DefaultTimezone     string
}

type SettingsResponse struct {
	TelegramAvailable bool       `json:"telegramAvailable"`
	TelegramLinked    bool       `json:"telegramLinked"`
	TelegramUsername  *string    `json:"telegramUsername"`
	LinkedAt          *time.Time `json:"linkedAt"`
	DailySummary      bool       `json:"dailySummary"`
	SummaryHour       int        `json:"summaryHour"`
	OnApplied         bool       `json:"onApplied"`
	OnQueue           bool       `json:"onQueue"`
	OnFailure         bool       `json:"onFailure"`
}

// UpdateSettingsRequest changes alert settings; send only what changes.
type UpdateSettingsRequest struct {
	DailySummary *bool `json:"dailySummary"`
	SummaryHour  *int  `json:"summaryHour" validate:"omitempty,gte=0,lte=23"`
	OnApplied    *bool `json:"onApplied"`
	OnQueue      *bool `json:"onQueue"`
	OnFailure    *bool `json:"onFailure"`
}

type LinkResponse struct {
	URL       string    `json:"url"`
	ExpiresAt time.Time `json:"expiresAt"`
}

type MessageResponse struct {
	Message string `json:"message"`
}
