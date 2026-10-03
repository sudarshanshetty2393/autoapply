package jobstatusenum

type JobStatus string

const (
	OPEN   JobStatus = "OPEN"
	CLOSED JobStatus = "CLOSED"
)

var JobStatusEnumMap = map[string]JobStatus{
	"OPEN":   OPEN,
	"CLOSED": CLOSED,
}
