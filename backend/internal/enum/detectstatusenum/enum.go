package detectstatusenum

// DetectStatus tracks finding out which job board a newly added company uses.
type DetectStatus string

const (
	PENDING DetectStatus = "PENDING"
	DONE    DetectStatus = "DONE"
	FAILED  DetectStatus = "FAILED"
)

var DetectStatusEnumMap = map[string]DetectStatus{
	"PENDING": PENDING,
	"DONE":    DONE,
	"FAILED":  FAILED,
}
