package applymodereasonenum

// ApplyModeReason says why a company is set to MANUAL.
type ApplyModeReason string

const (
	NO_HANDLER         ApplyModeReason = "NO_HANDLER"         // no form handler for its job board yet
	LOGIN_REQUIRED     ApplyModeReason = "LOGIN_REQUIRED"     // its careers page sends you to a sign-in first
	BLOCKED_REPEATEDLY ApplyModeReason = "BLOCKED_REPEATEDLY" // forms hit a login wall or CAPTCHA several times in a row
	SET_BY_ADMIN       ApplyModeReason = "SET_BY_ADMIN"
)

var ApplyModeReasonEnumMap = map[string]ApplyModeReason{
	"NO_HANDLER":         NO_HANDLER,
	"LOGIN_REQUIRED":     LOGIN_REQUIRED,
	"BLOCKED_REPEATEDLY": BLOCKED_REPEATEDLY,
	"SET_BY_ADMIN":       SET_BY_ADMIN,
}
