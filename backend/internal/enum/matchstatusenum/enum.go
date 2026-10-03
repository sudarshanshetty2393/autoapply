package matchstatusenum

type MatchStatus string

const (
	REVIEW      MatchStatus = "REVIEW"
	QUEUED      MatchStatus = "QUEUED"
	APPLYING    MatchStatus = "APPLYING"
	APPLIED     MatchStatus = "APPLIED"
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
	"NEEDS_INPUT": NEEDS_INPUT,
	"BLOCKED":     BLOCKED,
	"FAILED":      FAILED,
	"EXPIRED":     EXPIRED,
	"REJECTED":    REJECTED,
	"CANCELLED":   CANCELLED,
}

// Locked statuses are past the decision point: re-matching never changes them.
var Locked = []MatchStatus{APPLYING, APPLIED, NEEDS_INPUT, BLOCKED, FAILED, REJECTED, EXPIRED}
