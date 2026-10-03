package atsenum

type ATS string

const (
	GREENHOUSE      ATS = "GREENHOUSE"
	LEVER           ATS = "LEVER"
	ASHBY           ATS = "ASHBY"
	WORKDAY         ATS = "WORKDAY"
	SMARTRECRUITERS ATS = "SMARTRECRUITERS"
	WORKABLE        ATS = "WORKABLE"
	RECRUITEE       ATS = "RECRUITEE"
	DARWINBOX       ATS = "DARWINBOX"
	KEKA            ATS = "KEKA"
	ZOHO_RECRUIT    ATS = "ZOHO_RECRUIT"
	FRESHTEAM       ATS = "FRESHTEAM"
	UNKNOWN         ATS = "UNKNOWN"
)

var ATSEnumMap = map[string]ATS{
	"GREENHOUSE":      GREENHOUSE,
	"LEVER":           LEVER,
	"ASHBY":           ASHBY,
	"WORKDAY":         WORKDAY,
	"SMARTRECRUITERS": SMARTRECRUITERS,
	"WORKABLE":        WORKABLE,
	"RECRUITEE":       RECRUITEE,
	"DARWINBOX":       DARWINBOX,
	"KEKA":            KEKA,
	"ZOHO_RECRUIT":    ZOHO_RECRUIT,
	"FRESHTEAM":       FRESHTEAM,
	"UNKNOWN":         UNKNOWN,
}

// Crawlable lists the ATS types with a job adapter in Phase 1.
var Crawlable = []ATS{GREENHOUSE, LEVER, ASHBY}

// Appliable lists the ATS types with a form handler in Phase 1.
var Appliable = []ATS{GREENHOUSE, LEVER}
