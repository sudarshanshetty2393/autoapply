package manualreasonenum

// ManualReason says why a job is in the Manual apply list instead of being applied automatically.
type ManualReason string

const (
	MANUAL_COMPANY ManualReason = "MANUAL_COMPANY" // the company (or the user's override) is set to apply by hand
	NO_HANDLER     ManualReason = "NO_HANDLER"     // the bot has no form handler for this job board yet
	CAPTCHA        ManualReason = "CAPTCHA"
	LOGIN_REQUIRED ManualReason = "LOGIN_REQUIRED"
	NEEDS_INPUT    ManualReason = "NEEDS_INPUT" // a required question has no saved answer
	INTERRUPTED    ManualReason = "INTERRUPTED" // the worker stopped mid-form
)

var ManualReasonEnumMap = map[string]ManualReason{
	"MANUAL_COMPANY": MANUAL_COMPANY,
	"NO_HANDLER":     NO_HANDLER,
	"CAPTCHA":        CAPTCHA,
	"LOGIN_REQUIRED": LOGIN_REQUIRED,
	"NEEDS_INPUT":    NEEDS_INPUT,
	"INTERRUPTED":    INTERRUPTED,
}
