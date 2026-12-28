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
	AMAZON          ATS = "AMAZON"
	EIGHTFOLD       ATS = "EIGHTFOLD"
	ORACLE_HCM      ATS = "ORACLE_HCM"
	PHENOM          ATS = "PHENOM"
	CAREERS_SITE    ATS = "CAREERS_SITE"
	JOB_FEED        ATS = "JOB_FEED"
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
	"AMAZON":          AMAZON,
	"EIGHTFOLD":       EIGHTFOLD,
	"ORACLE_HCM":      ORACLE_HCM,
	"PHENOM":          PHENOM,
	"CAREERS_SITE":    CAREERS_SITE,
	"JOB_FEED":        JOB_FEED,
	"UNKNOWN":         UNKNOWN,
}

// Crawlable lists the ATS types with a job adapter. AMAZON is amazon.jobs; EIGHTFOLD and ORACLE_HCM
// (Oracle Recruiting Cloud) host many companies' own careers sites, as PHENOM does; CAREERS_SITE is read from a site's
// sitemap and JOB_FEED from its XML feed.
var Crawlable = []ATS{GREENHOUSE, LEVER, ASHBY, WORKDAY, KEKA, AMAZON, EIGHTFOLD, ORACLE_HCM, PHENOM, CAREERS_SITE, JOB_FEED}

// Appliable lists the ATS types with a form handler in Phase 1.
var Appliable = []ATS{GREENHOUSE, LEVER}
