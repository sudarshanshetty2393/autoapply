package companyapplymodeenum

// CompanyApplyMode says whether the bot fills a company's forms or the user applies by hand.
type CompanyApplyMode string

const (
	AUTO   CompanyApplyMode = "AUTO"
	MANUAL CompanyApplyMode = "MANUAL"
)

var CompanyApplyModeEnumMap = map[string]CompanyApplyMode{
	"AUTO":   AUTO,
	"MANUAL": MANUAL,
}
