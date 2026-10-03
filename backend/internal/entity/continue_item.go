package entity

import (
	"time"

	"github.com/lib/pq"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/queueitemstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/queuereasonenum"
)

// ContinueItem is an application the bot had to stop (Continue-later queue, requirements §6.2).
// It keeps everything needed to finish by hand: job, resume version, mapped answers, screenshot.
type ContinueItem struct {
	BaseModel
	UserId          string
	MatchId         string
	JobId           string
	CompanyId       string
	AttemptId       *string
	ResumeId        string
	ResumeVersionId string
	Reason          queuereasonenum.QueueReason
	Detail          string
	ApplyURL        string
	Answers         FilledAnswers `gorm:"type:jsonb"`
	ScreenshotKey   *string
	QuestionIds     pq.StringArray `gorm:"type:text[]"`
	Status          queueitemstatusenum.QueueItemStatus
	ResolvedAt      *time.Time
}

func (ContinueItem) TableName() string { return "continue_queue" }
