package tailor

import (
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/pkg/resumedoc"
)

// Settings come from RESUME_TAILOR* env settings.
type Settings struct {
	PrintMaxAttempts int
	MaxBodyBytes     int64 // a preview or edit request larger than this is refused
}

// ApproveRequest approves a match with its tailored resume, printed with Template (CLASSIC or MODERN).
type ApproveRequest struct {
	Template string `json:"template" validate:"omitempty,oneof=CLASSIC MODERN"`
	// CreatedAt is the tailoring the page shows; a different one (re-made in another tab) is refused
	CreatedAt *time.Time `json:"createdAt,omitempty"`
}

// EditRequest is the tailored resume as the user edited it in the review, with the template to print it with.
type EditRequest struct {
	// CreatedAt is the tailoring the edits were made on (required for an edit; ignored by the preview)
	CreatedAt time.Time     `json:"createdAt"`
	Doc       resumedoc.Doc `json:"doc"`
	Template  string        `json:"template" validate:"omitempty,oneof=CLASSIC MODERN"`
}

// PreviewResponse is the page and the job's must-have skills for a resume being edited.
type PreviewResponse struct {
	HTML       string   `json:"html"`
	NamedAfter []string `json:"namedAfter"`
	Missing    []string `json:"missing"`
}

// TailoredResponse is a match's tailored resume: what changed, the job's must-have skills it names before and
// after, the ones it can't (real gaps), and the page as it will print.
type TailoredResponse struct {
	// State is PROPOSED (to review), PRINTING, READY (sent for this job) or FAILED
	State       string              `json:"state"`
	Template    string              `json:"template"`
	Changes     []string            `json:"changes"`
	Removed     []resumedoc.Removed `json:"removed"`
	NamedBefore []string            `json:"namedBefore"`
	NamedAfter  []string            `json:"namedAfter"`
	Missing     []string            `json:"missing"`
	// Outdated: the match now uses another resume than the one this was made from
	Outdated bool `json:"outdated"`
	// the resume as it will be sent, the AI's proposal, and the user's resume it was made from (for before/after)
	Doc         resumedoc.Doc `json:"doc"`
	Proposed    resumedoc.Doc `json:"proposed"`
	Original    resumedoc.Doc `json:"original"`
	HTML        string        `json:"html"`
	TailorsLeft int           `json:"tailorsLeft"` // credits; -1: no limit
	TailorTries int           `json:"tailorTries"` // tries still free for this job
	CreatedAt   time.Time     `json:"createdAt"`
}
