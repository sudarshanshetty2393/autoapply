package entity

import (
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/tailorstateenum"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/resumedoc"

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
	// Picked: the user put this job in their matches themselves (Find jobs); a re-match leaves it alone
	Picked bool
	// ApprovedByUser: the user approved it, so a re-match keeps it queued; one queued by the apply mode has to earn it again
	ApprovedByUser bool

	// a resume tailored for this job (nil: none); written only by the tailoring, never by a re-match
	Tailored      JSON[TailoredResume] `gorm:"type:jsonb"`
	TailoredKey   *string              // the printed PDF in object storage
	TailoredState *tailorstateenum.TailorState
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

// TailoredResume is a resume reworded for one job, with what changed, kept with the match.
type TailoredResume struct {
	// BaseVersionId is the resume version it was made from
	BaseVersionId string `json:"baseVersionId"`
	Template      string `json:"template"`
	FileName      string `json:"fileName"`
	// Doc is the resume as it will be sent (the AI's proposal with the user's edits); Proposed is the AI's own
	Doc      resumedoc.Doc       `json:"doc"`
	Proposed resumedoc.Doc       `json:"proposed"`
	Changes  []string            `json:"changes"`
	Removed  []resumedoc.Removed `json:"removed"`
	// the job's must-have skills the resume names, before and after; the ones it can't name (real gaps)
	NamedBefore []string  `json:"namedBefore"`
	NamedAfter  []string  `json:"namedAfter"`
	Missing     []string  `json:"missing"`
	CreatedAt   time.Time `json:"createdAt"`
}

// TailoredFile is the tailored resume to send for this match: only one the user approved the match with and that is
// printed (READY). A proposal the user didn't approve, one still printing or a failed one is never sent, so a match
// queued by automatic applying always sends the user's own resume. Approving normally, or a re-match bringing the
// match back, clears it (matching.saveMatch); the version check is the last guard.
func (m UserJobMatch) TailoredFile() (key string, fileName string, ok bool) {
	if m.Tailored.Val == nil || m.TailoredKey == nil || m.TailoredState == nil || *m.TailoredState != tailorstateenum.READY ||
		m.Tailored.Val.BaseVersionId != m.ResumeVersionId { // made from another resume than the one this match uses
		return "", "", false
	}

	return *m.TailoredKey, m.Tailored.Val.FileName, true
}
