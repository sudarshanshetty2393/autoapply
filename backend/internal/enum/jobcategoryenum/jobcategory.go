package jobcategoryenum

// JobCategory is the kind of work a job is for. The job reader sorts every job into one, and users pick the
// ones they want from Selectable.
type JobCategory string

const (
	BACKEND    JobCategory = "BACKEND"
	FRONTEND   JobCategory = "FRONTEND"
	FULL_STACK JobCategory = "FULL_STACK"
	MOBILE     JobCategory = "MOBILE"
	DATA       JobCategory = "DATA"
	DEVOPS     JobCategory = "DEVOPS"
	ML         JobCategory = "ML"
	QA         JobCategory = "QA"
	SECURITY   JobCategory = "SECURITY"
	PRODUCT    JobCategory = "PRODUCT"
	ANALYTICS  JobCategory = "ANALYTICS"
	DESIGN     JobCategory = "DESIGN"
	SALES      JobCategory = "SALES"
	MARKETING  JobCategory = "MARKETING"
	SUPPORT    JobCategory = "SUPPORT"
	OPERATIONS JobCategory = "OPERATIONS"
	FINANCE    JobCategory = "FINANCE"
	HR         JobCategory = "HR"
	LEGAL      JobCategory = "LEGAL"
	OTHER      JobCategory = "OTHER"
)

// Selectable are the categories a search can ask for, in display order (OTHER is only a reading result).
var Selectable = []JobCategory{
	BACKEND, FRONTEND, FULL_STACK, MOBILE, DATA, DEVOPS, ML, QA, SECURITY,
	PRODUCT, ANALYTICS, DESIGN, SALES, MARKETING, SUPPORT, OPERATIONS, FINANCE, HR, LEGAL,
}

var JobCategoryEnumMap = map[string]JobCategory{
	"BACKEND":    BACKEND,
	"FRONTEND":   FRONTEND,
	"FULL_STACK": FULL_STACK,
	"MOBILE":     MOBILE,
	"DATA":       DATA,
	"DEVOPS":     DEVOPS,
	"ML":         ML,
	"QA":         QA,
	"SECURITY":   SECURITY,
	"PRODUCT":    PRODUCT,
	"ANALYTICS":  ANALYTICS,
	"DESIGN":     DESIGN,
	"SALES":      SALES,
	"MARKETING":  MARKETING,
	"SUPPORT":    SUPPORT,
	"OPERATIONS": OPERATIONS,
	"FINANCE":    FINANCE,
	"HR":         HR,
	"LEGAL":      LEGAL,
	"OTHER":      OTHER,
}
