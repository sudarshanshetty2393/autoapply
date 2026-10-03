package control

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/controlstateenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
)

// Settings: defaults for new users and hard caps, from CONTROLS_* env settings.
type Settings struct {
	DefaultDryRun                 bool
	DefaultDailyLimit             int
	DefaultPerCompanyMonthlyLimit int
	DefaultMaxPerHour             int
	DefaultActiveHoursStart       string
	DefaultActiveHoursEnd         string
	DefaultRunEveryHours          int
	DefaultTimezone               string
	MaxDailyLimit                 int
	MaxPerHourLimit               int
	MaxPerCompanyMonthlyLimit     int
}

// UsageCounter counts submitted (or dry-run) applications for the limits.
type UsageCounter interface {
	CountApplicationsSince(ctx context.Context, userId string, since time.Time) (int64, httperror.AppError)
	CountApplicationsTotal(ctx context.Context, userId string) (int64, httperror.AppError)
}

// QueueCanceller cancels a user's queued applications when they press Stop.
type QueueCanceller interface {
	CancelQueued(ctx context.Context, userId string, db *gorm.DB) (int64, httperror.AppError)
}

type CanRunResult struct {
	Allowed bool   `json:"allowed"`
	Reason  string `json:"reason"`
}

type UsageResponse struct {
	AppliedToday    int64 `json:"appliedToday"`
	AppliedThisHour int64 `json:"appliedThisHour"`
	AppliedTotal    int64 `json:"appliedTotal"`
}

type ControlsResponse struct {
	State                  controlstateenum.ControlState `json:"state"`
	PauseUntil             *time.Time                    `json:"pauseUntil"`
	StateReason            *string                       `json:"stateReason"`
	DryRun                 bool                          `json:"dryRun"`
	DailyLimit             int                           `json:"dailyLimit"`
	PerCompanyMonthlyLimit int                           `json:"perCompanyMonthlyLimit"`
	MaxPerHour             int                           `json:"maxPerHour"`
	ActiveHoursStart       string                        `json:"activeHoursStart"`
	ActiveHoursEnd         string                        `json:"activeHoursEnd"`
	Timezone               string                        `json:"timezone"`
	RunEveryHours          int                           `json:"runEveryHours"`
	AutoStopAfterTotal     *int                          `json:"autoStopAfterTotal"`
	AutoStopOnOffer        bool                          `json:"autoStopOnOffer"`
	Usage                  UsageResponse                 `json:"usage"`
	CanRun                 CanRunResult                  `json:"canRun"`
}

// UpdateControlsRequest changes settings; send only what changes. autoStopAfterTotal 0 turns it off.
type UpdateControlsRequest struct {
	DryRun                 *bool   `json:"dryRun"`
	DailyLimit             *int    `json:"dailyLimit"`
	PerCompanyMonthlyLimit *int    `json:"perCompanyMonthlyLimit"`
	MaxPerHour             *int    `json:"maxPerHour"`
	ActiveHoursStart       *string `json:"activeHoursStart"`
	ActiveHoursEnd         *string `json:"activeHoursEnd"`
	Timezone               *string `json:"timezone"`
	RunEveryHours          *int    `json:"runEveryHours"`
	AutoStopAfterTotal     *int    `json:"autoStopAfterTotal"`
	AutoStopOnOffer        *bool   `json:"autoStopOnOffer"`
}

type PauseRequest struct {
	Until *string `json:"until"`
}
