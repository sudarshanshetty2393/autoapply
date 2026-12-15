package tailor

import (
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/pkg/resumedoc"
)

// Settings come from RESUME_TAILOR* env settings.
type Settings struct {
	TailorsPerDay    int
	PrintMaxAttempts int
	Location         *time.Location
}

// ApproveRequest approves a match with its tailored resume, printed with Template (CLASSIC or MODERN).
type ApproveRequest struct {
	Template string `json:"template" validate:"omitempty,oneof=CLASSIC MODERN"`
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
	Outdated    bool      `json:"outdated"`
	HTML        string    `json:"html"`
	TailorsLeft int       `json:"tailorsLeft"`
	CreatedAt   time.Time `json:"createdAt"`
}
