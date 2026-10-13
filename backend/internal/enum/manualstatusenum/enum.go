package manualstatusenum

// ManualStatus tracks an item in the Manual apply list.
type ManualStatus string

const (
	PENDING  ManualStatus = "PENDING"  // waiting for the user
	REQUEUED ManualStatus = "REQUEUED" // its questions were answered, so the bot tries again by itself
	APPLIED  ManualStatus = "APPLIED"  // the user applied by hand
	SKIPPED  ManualStatus = "SKIPPED"  // hidden for good
	SNOOZED  ManualStatus = "SNOOZED"  // hidden until snooze_until
	EXPIRED  ManualStatus = "EXPIRED"  // the job closed
	ARCHIVED ManualStatus = "ARCHIVED" // left pending too long (MANUAL_ARCHIVEDAYS)
	BOT_DONE ManualStatus = "BOT_DONE" // after its questions were answered the bot finished the form (dry run or sent)
)

var ManualStatusEnumMap = map[string]ManualStatus{
	"PENDING":  PENDING,
	"REQUEUED": REQUEUED,
	"APPLIED":  APPLIED,
	"SKIPPED":  SKIPPED,
	"SNOOZED":  SNOOZED,
	"EXPIRED":  EXPIRED,
	"ARCHIVED": ARCHIVED,
	"BOT_DONE": BOT_DONE,
}

// Waiting are the statuses of an item that still needs the user (shown and counted as to do).
var Waiting = []ManualStatus{PENDING, SNOOZED}
