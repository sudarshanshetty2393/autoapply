package matchstatusenum

import "slices"

type MatchStatus string

const (
	REVIEW      MatchStatus = "REVIEW"
	QUEUED      MatchStatus = "QUEUED"
	APPLYING    MatchStatus = "APPLYING"
	APPLIED     MatchStatus = "APPLIED"
	DRY_RUN     MatchStatus = "DRY_RUN"
	NEEDS_INPUT MatchStatus = "NEEDS_INPUT"
	BLOCKED     MatchStatus = "BLOCKED"
	FAILED      MatchStatus = "FAILED"
	EXPIRED     MatchStatus = "EXPIRED"
	REJECTED    MatchStatus = "REJECTED"
	CANCELLED   MatchStatus = "CANCELLED"
)

var MatchStatusEnumMap = map[string]MatchStatus{
	"REVIEW":      REVIEW,
	"QUEUED":      QUEUED,
	"APPLYING":    APPLYING,
	"APPLIED":     APPLIED,
	"DRY_RUN":     DRY_RUN,
	"NEEDS_INPUT": NEEDS_INPUT,
	"BLOCKED":     BLOCKED,
	"FAILED":      FAILED,
	"EXPIRED":     EXPIRED,
	"REJECTED":    REJECTED,
	"CANCELLED":   CANCELLED,
}

// Locked statuses are past the decision point: re-matching never changes them.
var Locked = []MatchStatus{APPLYING, APPLIED, DRY_RUN, NEEDS_INPUT, BLOCKED, FAILED, REJECTED, EXPIRED}

// Unsent statuses ended with nothing sent: the job can be brought back to review.
var Unsent = []MatchStatus{REJECTED, CANCELLED, EXPIRED}

// Undecided matches weren't approved by anyone: a plan that limits matches shows their job only once it is opened.
func Undecided(s MatchStatus) bool { return s == REVIEW || slices.Contains(Unsent, s) }
