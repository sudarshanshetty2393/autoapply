package notificationkindenum

// NotificationKind is what a message is about.
type NotificationKind string

const (
	APPLIED  NotificationKind = "APPLIED"
	QUEUE    NotificationKind = "QUEUE"
	FAILED   NotificationKind = "FAILED"
	SUMMARY  NotificationKind = "SUMMARY"
	LINKED   NotificationKind = "LINKED"
	FOLLOWED NotificationKind = "FOLLOWED"
	PLAN     NotificationKind = "PLAN"
)

var NotificationKindEnumMap = map[string]NotificationKind{
	"APPLIED":  APPLIED,
	"QUEUE":    QUEUE,
	"FAILED":   FAILED,
	"SUMMARY":  SUMMARY,
	"LINKED":   LINKED,
	"FOLLOWED": FOLLOWED,
	"PLAN":     PLAN,
}
