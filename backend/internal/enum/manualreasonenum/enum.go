package manualreasonenum

// ManualReason says why a job is in the Manual apply list instead of being applied automatically.
type ManualReason string

const (
	APPROVED       ManualReason = "APPROVED"       // the user approved it while the bot is off (APPLY_BOTENABLED)
	MANUAL_COMPANY ManualReason = "MANUAL_COMPANY" // the company (or the user's override) is set to apply by hand
	NO_HANDLER     ManualReason = "NO_HANDLER"     // the bot has no form handler for this job board yet
	CAPTCHA        ManualReason = "CAPTCHA"
	LOGIN_REQUIRED ManualReason = "LOGIN_REQUIRED"
	NEEDS_INPUT    ManualReason = "NEEDS_INPUT"    // a required question has no saved answer
	INTERRUPTED    ManualReason = "INTERRUPTED"    // the worker stopped mid-form
	SUBMIT_REFUSED ManualReason = "SUBMIT_REFUSED" // on Submit the form showed errors; nothing was sent
	EMAIL_CODE     ManualReason = "EMAIL_CODE"     // on Submit the site asked for a code from the candidate's email
)

var ManualReasonEnumMap = map[string]ManualReason{
	"APPROVED":       APPROVED,
	"MANUAL_COMPANY": MANUAL_COMPANY,
	"NO_HANDLER":     NO_HANDLER,
	"CAPTCHA":        CAPTCHA,
	"LOGIN_REQUIRED": LOGIN_REQUIRED,
	"NEEDS_INPUT":    NEEDS_INPUT,
	"INTERRUPTED":    INTERRUPTED,
	"SUBMIT_REFUSED": SUBMIT_REFUSED,
	"EMAIL_CODE":     EMAIL_CODE,
}
