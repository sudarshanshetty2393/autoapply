package entity

import (
	"time"

	"github.com/lib/pq"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/manualreasonenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/manualstatusenum"
)

// ManualApplyItem is a matched job the bot can't submit: the user applies by hand.
// It keeps everything needed for that: job, JD snapshot, resume version, filled answers, screenshot.
// One item per user and job, ever.
type ManualApplyItem struct {
	BaseModel
	UserId          string
	MatchId         string
	JobId           string
	CompanyId       string
	AttemptId       *string
	ResumeId        string
	ResumeVersionId string
	Reason          manualreasonenum.ManualReason
	Detail          string
	ApplyURL        string
	JdSnapshot      string
	MatchScore      *float64
	MatchReason     *string
	Tier            int
	JobPostedAt     *time.Time
	Answers         FilledAnswers `gorm:"type:jsonb"`
	ScreenshotKey   *string
	QuestionIds     pq.StringArray `gorm:"type:text[]"`
	Status          manualstatusenum.ManualStatus
	SnoozeUntil     *time.Time
	ResolvedAt      *time.Time
}

func (ManualApplyItem) TableName() string { return "manual_apply_items" }
