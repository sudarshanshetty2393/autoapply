package jobcategoryenum

// JobCategory is the kind of work a job is for. The job reader sorts every job into one, and users pick the
// ones they want from Selectable.
type JobCategory string

const (
	// Software & IT
	BACKEND    JobCategory = "BACKEND"
	FRONTEND   JobCategory = "FRONTEND"
	FULL_STACK JobCategory = "FULL_STACK"
	MOBILE     JobCategory = "MOBILE"
	DEVOPS     JobCategory = "DEVOPS"
	QA         JobCategory = "QA"
	SECURITY   JobCategory = "SECURITY"
	EMBEDDED   JobCategory = "EMBEDDED"
	GAME_DEV   JobCategory = "GAME_DEV"
	IT_SUPPORT JobCategory = "IT_SUPPORT"
	NETWORKING JobCategory = "NETWORKING"
	ERP_CRM    JobCategory = "ERP_CRM"
	// Data & AI
	DATA      JobCategory = "DATA"
	ML        JobCategory = "ML"
	ANALYTICS JobCategory = "ANALYTICS"
	// Core engineering
	HARDWARE      JobCategory = "HARDWARE"
	ELECTRICAL    JobCategory = "ELECTRICAL"
	MECHANICAL    JobCategory = "MECHANICAL"
	CIVIL         JobCategory = "CIVIL"
	CHEMICAL      JobCategory = "CHEMICAL"
	MANUFACTURING JobCategory = "MANUFACTURING"
	FIELD_SERVICE JobCategory = "FIELD_SERVICE"
	// Business
	PRODUCT    JobCategory = "PRODUCT"
	SALES      JobCategory = "SALES"
	SOLUTIONS  JobCategory = "SOLUTIONS"
	MARKETING  JobCategory = "MARKETING"
	SUPPORT    JobCategory = "SUPPORT"
	OPERATIONS JobCategory = "OPERATIONS"
	FINANCE    JobCategory = "FINANCE"
	BANKING    JobCategory = "BANKING"
	HR         JobCategory = "HR"
	LEGAL      JobCategory = "LEGAL"
	CONSULTING JobCategory = "CONSULTING"
	ADMIN      JobCategory = "ADMIN"
	// Creative & media
	DESIGN  JobCategory = "DESIGN"
	CONTENT JobCategory = "CONTENT"
	MEDIA   JobCategory = "MEDIA"
	// Healthcare & science
	HEALTHCARE JobCategory = "HEALTHCARE"
	PHARMA     JobCategory = "PHARMA"
	SCIENCE    JobCategory = "SCIENCE"
	// Education & services
	EDUCATION   JobCategory = "EDUCATION"
	HOSPITALITY JobCategory = "HOSPITALITY"
	RETAIL      JobCategory = "RETAIL"

	OTHER JobCategory = "OTHER"
)

// Selectable are the categories a search can ask for, in display order (OTHER is only a reading result).
var Selectable = []JobCategory{
	BACKEND, FRONTEND, FULL_STACK, MOBILE, DEVOPS, QA, SECURITY, EMBEDDED, GAME_DEV, IT_SUPPORT, NETWORKING, ERP_CRM,
	DATA, ML, ANALYTICS,
	HARDWARE, ELECTRICAL, MECHANICAL, CIVIL, CHEMICAL, MANUFACTURING, FIELD_SERVICE,
	PRODUCT, SALES, SOLUTIONS, MARKETING, SUPPORT, OPERATIONS, FINANCE, BANKING, HR, LEGAL, CONSULTING, ADMIN,
	DESIGN, CONTENT, MEDIA,
	HEALTHCARE, PHARMA, SCIENCE,
	EDUCATION, HOSPITALITY, RETAIL,
}

// Software are the kinds of software work: a generic software title ("Software Engineer", "SDE II") may be any of
// them, so a search for any of them sees it, and the job reader decides which it is.
var Software = []JobCategory{BACKEND, FRONTEND, FULL_STACK, MOBILE, DEVOPS, QA, SECURITY, EMBEDDED, GAME_DEV, DATA, ML}

// Related are pairs of categories close enough that asking for one lets the other through (at a lower role score).
var Related = [][2]JobCategory{
	{FULL_STACK, BACKEND},
	{FULL_STACK, FRONTEND},
	{EMBEDDED, HARDWARE},
	{NETWORKING, IT_SUPPORT},
	{SOLUTIONS, SALES},
	{CONTENT, MARKETING},
	{MEDIA, DESIGN},
	{PHARMA, SCIENCE},
	{MECHANICAL, MANUFACTURING},
}

// AreRelated reports whether a and b are a Related pair, in either order.
func AreRelated(a string, b string) bool {
	for _, p := range Related {
		if (string(p[0]) == a && string(p[1]) == b) || (string(p[0]) == b && string(p[1]) == a) {
			return true
		}
	}

	return false
}

var JobCategoryEnumMap = func() map[string]JobCategory {
	m := make(map[string]JobCategory, len(Selectable)+1)
	for _, c := range Selectable {
		m[string(c)] = c
	}
	m[string(OTHER)] = OTHER

	return m
}()
