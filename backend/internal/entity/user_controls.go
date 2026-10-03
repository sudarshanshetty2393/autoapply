package entity

import (
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/controlstateenum"
)

// UserControls is the master switch and pacing settings for one user.
type UserControls struct {
	BaseModel
	UserId                 string
	State                  controlstateenum.ControlState
	PauseUntil             *time.Time
	StateReason            *string
	DryRun                 bool
	DailyLimit             int
	PerCompanyMonthlyLimit int
	MaxPerHour             int
	ActiveHoursStart       string
	ActiveHoursEnd         string
	Timezone               string
	RunEveryHours          int
	AutoStopAfterTotal     *int
	AutoStopOnOffer        bool
	LastRunStartedAt       *time.Time
	NextApplyAt            *time.Time
}

func (UserControls) TableName() string { return "user_controls" }
