package attemptstatusenum

// AttemptStatus is where one browser attempt to fill an application ended.
type AttemptStatus string

const (
	STARTED     AttemptStatus = "STARTED"
	DONE        AttemptStatus = "DONE"
	BLOCKED     AttemptStatus = "BLOCKED"
	NEEDS_INPUT AttemptStatus = "NEEDS_INPUT"
	FAILED      AttemptStatus = "FAILED"
	EXPIRED     AttemptStatus = "EXPIRED"
	INTERRUPTED AttemptStatus = "INTERRUPTED"
)

var AttemptStatusEnumMap = map[string]AttemptStatus{
	"STARTED":     STARTED,
	"DONE":        DONE,
	"BLOCKED":     BLOCKED,
	"NEEDS_INPUT": NEEDS_INPUT,
	"FAILED":      FAILED,
	"EXPIRED":     EXPIRED,
	"INTERRUPTED": INTERRUPTED,
}
