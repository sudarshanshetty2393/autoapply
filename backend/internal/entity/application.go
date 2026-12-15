package entity

import (
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/applicationoriginenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/applicationstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
)

// Application is one history record (requirements §7): what was sent, where, with which
// exact resume version, plus a snapshot of the JD because postings disappear.
type Application struct {
	BaseModel
	UserId              string
	MatchId             *string
	JobId               string
	CompanyId           string
	AttemptId           *string
	ResumeId            string
	ResumeVersionId     string
	CompanyName         string
	JobTitle            string
	Locations           string
	Source              atsenum.ATS
	ApplyURL            string
	JdSnapshot          string
	CtcListed           *string
	CtcEstimateLpa      *float64
	CtcSource           string
	MatchScore          *float64
	MatchReason         *string
	Tier                int
	Answers             FilledAnswers `gorm:"type:jsonb"`
	ScreenshotBeforeKey *string
	ScreenshotAfterKey  *string
	ConfirmationText    *string
	IsDryRun            bool
	Origin              applicationoriginenum.ApplicationOrigin
	Status              applicationstatusenum.ApplicationStatus
	StatusChangedAt     time.Time
	AppliedAt           time.Time
	Tailored            bool // the resume sent was tailored for this job
}

// ApplicationEvent is one status change in an application's timeline.
type ApplicationEvent struct {
	BaseModel
	ApplicationId string
	UserId        string
	FromStatus    *string
	ToStatus      string
	Note          *string
}
