package entity

import (
	"time"

	"github.com/lib/pq"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/ctcsourceenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/matchstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/resumepickenum"
)

// UserJobMatch is one job that passed a user's filters, with the chosen resume version.
type UserJobMatch struct {
	BaseModel
	UserId          string
	JobId           string
	CompanyId       string
	SearchProfileId string
	ResumeId        string
	ResumeVersionId string
	Score           float64
	ScoreBreakdown  StringMap      `gorm:"type:jsonb"`
	MissingSkills   pq.StringArray `gorm:"type:text[]"`
	Reason          string
	Tier            int
	Status          matchstatusenum.MatchStatus
	DedupHash       string
	JobPostedAt     *time.Time
	CtcEstimateLpa  *float64
	CtcSource       ctcsourceenum.CtcSource
	StatusReason    *string
	ResumePick      resumepickenum.ResumePick
	ResumeReason    *string
}

// SkippedJob records why a job was not matched for a user's search profile.
type SkippedJob struct {
	BaseModel
	UserId          string
	JobId           string
	SearchProfileId string
	Stage           string
	Reason          string
}
