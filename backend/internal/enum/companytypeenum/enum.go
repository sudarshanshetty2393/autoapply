package companytypeenum

type CompanyType string

const (
	PRODUCT CompanyType = "PRODUCT"
	STARTUP CompanyType = "STARTUP"
	MNC     CompanyType = "MNC"
	SERVICE CompanyType = "SERVICE"
)

var CompanyTypeEnumMap = map[string]CompanyType{
	"PRODUCT": PRODUCT,
	"STARTUP": STARTUP,
	"MNC":     MNC,
	"SERVICE": SERVICE,
}
