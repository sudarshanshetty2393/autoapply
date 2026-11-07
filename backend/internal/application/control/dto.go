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
	DefaultTimezone               string
	MaxDailyLimit                 int
	MaxPerHourLimit               int
	MaxPerCompanyMonthlyLimit     int
	SubmitEnabled                 bool // the server's main submit switch (APPLY_SUBMITENABLED)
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
	PauseUntil             *time.Time                    `json:"pauseUntil" extensions:"x-nullable"`
	StateReason            *string                       `json:"stateReason" extensions:"x-nullable"`
	DryRun                 bool                          `json:"dryRun"`
	DailyLimit             int                           `json:"dailyLimit"`
	PerCompanyMonthlyLimit int                           `json:"perCompanyMonthlyLimit"`
	MaxPerHour             int                           `json:"maxPerHour"`
	ActiveHoursStart       string                        `json:"activeHoursStart"`
	ActiveHoursEnd         string                        `json:"activeHoursEnd"`
	Timezone               string                        `json:"timezone"`
	AutoStopAfterTotal     *int                          `json:"autoStopAfterTotal" extensions:"x-nullable"`
	AutoStopOnOffer        bool                          `json:"autoStopOnOffer"`
	InActiveHours          bool                          `json:"inActiveHours"` // Start is refused outside them
	Usage                  UsageResponse                 `json:"usage"`
	CanRun                 CanRunResult                  `json:"canRun"`
	// SubmitEnabled is the server's main switch: while false nothing is submitted for anyone
	SubmitEnabled bool `json:"submitEnabled"`
}

// UpdateControlsRequest changes settings; send only what changes. autoStopAfterTotal 0 turns it off.
type UpdateControlsRequest struct {
	DryRun                 *bool   `json:"dryRun,omitempty" extensions:"x-nullable"`
	DailyLimit             *int    `json:"dailyLimit,omitempty" extensions:"x-nullable"`
	PerCompanyMonthlyLimit *int    `json:"perCompanyMonthlyLimit,omitempty" extensions:"x-nullable"`
	MaxPerHour             *int    `json:"maxPerHour,omitempty" extensions:"x-nullable"`
	ActiveHoursStart       *string `json:"activeHoursStart,omitempty" extensions:"x-nullable"`
	ActiveHoursEnd         *string `json:"activeHoursEnd,omitempty" extensions:"x-nullable"`
	Timezone               *string `json:"timezone,omitempty" extensions:"x-nullable"`
	AutoStopAfterTotal     *int    `json:"autoStopAfterTotal,omitempty" extensions:"x-nullable"`
	AutoStopOnOffer        *bool   `json:"autoStopOnOffer,omitempty" extensions:"x-nullable"`
}

type PauseRequest struct {
	Until *string `json:"until,omitempty" extensions:"x-nullable"`
}
