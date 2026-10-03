package entity

import (
	"time"

	"github.com/lib/pq"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/attemptstatusenum"
)

// ApplyAttempt is one browser run on one application form. A real (not dry-run)
// DONE attempt exists at most once per user and job.
type ApplyAttempt struct {
	BaseModel
	UserId          string
	MatchId         string
	JobId           string
	CompanyId       string
	ResumeVersionId string
	ATS             atsenum.ATS `gorm:"column:ats"`
	Status          attemptstatusenum.AttemptStatus
	IsDryRun        bool
	Manual          bool
	FormURL         string
	FinalURL        *string
	Answers         FilledAnswers  `gorm:"type:jsonb"`
	Notes           pq.StringArray `gorm:"type:text[]"`
	ScreenshotKey   *string
	Error           *string
	StartedAt       time.Time
	FinishedAt      *time.Time
}
