package queuereasonenum

// QueueReason says why an application landed in the Continue-later queue.
type QueueReason string

const (
	CAPTCHA        QueueReason = "CAPTCHA"
	LOGIN_REQUIRED QueueReason = "LOGIN_REQUIRED"
	NEEDS_INPUT    QueueReason = "NEEDS_INPUT"
	UNSUPPORTED    QueueReason = "UNSUPPORTED"
	INTERRUPTED    QueueReason = "INTERRUPTED"
)

var QueueReasonEnumMap = map[string]QueueReason{
	"CAPTCHA":        CAPTCHA,
	"LOGIN_REQUIRED": LOGIN_REQUIRED,
	"NEEDS_INPUT":    NEEDS_INPUT,
	"UNSUPPORTED":    UNSUPPORTED,
	"INTERRUPTED":    INTERRUPTED,
}
