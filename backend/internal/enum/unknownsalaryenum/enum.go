package unknownsalaryenum

type UnknownSalaryRule string

const (
	SKIP          UnknownSalaryRule = "SKIP"
	BAND_ESTIMATE UnknownSalaryRule = "BAND_ESTIMATE"
	REVIEW        UnknownSalaryRule = "REVIEW"
)

var UnknownSalaryRuleEnumMap = map[string]UnknownSalaryRule{
	"SKIP":          SKIP,
	"BAND_ESTIMATE": BAND_ESTIMATE,
	"REVIEW":        REVIEW,
}
