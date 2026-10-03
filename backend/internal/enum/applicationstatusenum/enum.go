package applicationstatusenum

// ApplicationStatus is where an application stands with the company (requirements §7).
type ApplicationStatus string

const (
	APPLIED     ApplicationStatus = "APPLIED"
	VIEWED      ApplicationStatus = "VIEWED"
	ASSESSMENT  ApplicationStatus = "ASSESSMENT"
	INTERVIEW   ApplicationStatus = "INTERVIEW"
	OFFER       ApplicationStatus = "OFFER"
	REJECTED    ApplicationStatus = "REJECTED"
	NO_RESPONSE ApplicationStatus = "NO_RESPONSE"
)

var ApplicationStatusEnumMap = map[string]ApplicationStatus{
	"APPLIED":     APPLIED,
	"VIEWED":      VIEWED,
	"ASSESSMENT":  ASSESSMENT,
	"INTERVIEW":   INTERVIEW,
	"OFFER":       OFFER,
	"REJECTED":    REJECTED,
	"NO_RESPONSE": NO_RESPONSE,
}

// Responded statuses mean the company reacted (used for response-rate stats).
var Responded = []ApplicationStatus{VIEWED, ASSESSMENT, INTERVIEW, OFFER, REJECTED}
