package notificationstatusenum

// NotificationStatus tracks one outgoing message.
type NotificationStatus string

const (
	PENDING NotificationStatus = "PENDING"
	SENT    NotificationStatus = "SENT"
	FAILED  NotificationStatus = "FAILED"
	SKIPPED NotificationStatus = "SKIPPED"
)

var NotificationStatusEnumMap = map[string]NotificationStatus{
	"PENDING": PENDING,
	"SENT":    SENT,
	"FAILED":  FAILED,
	"SKIPPED": SKIPPED,
}
