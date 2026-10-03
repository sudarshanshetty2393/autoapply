package queueitemstatusenum

// QueueItemStatus tracks a Continue-later item.
type QueueItemStatus string

const (
	OPEN      QueueItemStatus = "OPEN"
	REQUEUED  QueueItemStatus = "REQUEUED"
	DONE      QueueItemStatus = "DONE"
	DISMISSED QueueItemStatus = "DISMISSED"
	EXPIRED   QueueItemStatus = "EXPIRED"
)

var QueueItemStatusEnumMap = map[string]QueueItemStatus{
	"OPEN":      OPEN,
	"REQUEUED":  REQUEUED,
	"DONE":      DONE,
	"DISMISSED": DISMISSED,
	"EXPIRED":   EXPIRED,
}
