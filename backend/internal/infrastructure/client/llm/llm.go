// Package llm analyses job descriptions and maps form labels with an LLM. Only the
// job description text or a form label is ever sent, never personal data.
package llm

import (
	"context"
	"errors"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/jobcategoryenum"
)

// Role categories (requirements §5), the job categories as plain strings.
const (
	RoleBackend     = string(jobcategoryenum.BACKEND)
	RoleFrontend    = string(jobcategoryenum.FRONTEND)
	RoleFullStack   = string(jobcategoryenum.FULL_STACK)
	RoleMobile      = string(jobcategoryenum.MOBILE)
	RoleData        = string(jobcategoryenum.DATA)
	RoleDevOps      = string(jobcategoryenum.DEVOPS)
	RoleML          = string(jobcategoryenum.ML)
	RoleQA          = string(jobcategoryenum.QA)
	RoleSecurity    = string(jobcategoryenum.SECURITY)
	RoleProduct     = string(jobcategoryenum.PRODUCT)
	RoleAnalytics   = string(jobcategoryenum.ANALYTICS)
	RoleDesign      = string(jobcategoryenum.DESIGN)
	RoleSales       = string(jobcategoryenum.SALES)
	RoleMarketing   = string(jobcategoryenum.MARKETING)
	RoleSupport     = string(jobcategoryenum.SUPPORT)
	RoleOperations  = string(jobcategoryenum.OPERATIONS)
	RoleFinance     = string(jobcategoryenum.FINANCE)
	RoleHR          = string(jobcategoryenum.HR)
	RoleLegal       = string(jobcategoryenum.LEGAL)
	RoleEmbedded    = string(jobcategoryenum.EMBEDDED)
	RoleGameDev     = string(jobcategoryenum.GAME_DEV)
	RoleITSupport   = string(jobcategoryenum.IT_SUPPORT)
	RoleNetworking  = string(jobcategoryenum.NETWORKING)
	RoleERPCRM      = string(jobcategoryenum.ERP_CRM)
	RoleHardware    = string(jobcategoryenum.HARDWARE)
	RoleElectrical  = string(jobcategoryenum.ELECTRICAL)
	RoleMechanical  = string(jobcategoryenum.MECHANICAL)
	RoleCivil       = string(jobcategoryenum.CIVIL)
	RoleChemical    = string(jobcategoryenum.CHEMICAL)
	RoleMfg         = string(jobcategoryenum.MANUFACTURING)
	RoleField       = string(jobcategoryenum.FIELD_SERVICE)
	RoleSolutions   = string(jobcategoryenum.SOLUTIONS)
	RoleBanking     = string(jobcategoryenum.BANKING)
	RoleConsulting  = string(jobcategoryenum.CONSULTING)
	RoleAdmin       = string(jobcategoryenum.ADMIN)
	RoleContent     = string(jobcategoryenum.CONTENT)
	RoleMedia       = string(jobcategoryenum.MEDIA)
	RoleHealthcare  = string(jobcategoryenum.HEALTHCARE)
	RolePharma      = string(jobcategoryenum.PHARMA)
	RoleScience     = string(jobcategoryenum.SCIENCE)
	RoleEducation   = string(jobcategoryenum.EDUCATION)
	RoleHospitality = string(jobcategoryenum.HOSPITALITY)
	RoleRetail      = string(jobcategoryenum.RETAIL)
	RoleOther       = string(jobcategoryenum.OTHER)

	SeniorityIntern  = "INTERN"
	SeniorityJunior  = "JUNIOR"
	SeniorityMid     = "MID"
	SenioritySenior  = "SENIOR"
	SeniorityStaff   = "STAFF"
	SeniorityManager = "MANAGER"
	SeniorityUnknown = "UNKNOWN"

	NoMatchKey      = "NONE"
	ProviderKeyword = "keyword"
)

var (
	RoleCategories = roleCategories()
	Seniorities    = []string{
		SeniorityIntern, SeniorityJunior, SeniorityMid, SenioritySenior, SeniorityStaff, SeniorityManager, SeniorityUnknown,
	}

	ErrNotConfigured = errors.New("llm: provider not configured")
	ErrInvalidOutput = errors.New("llm: invalid output")
)

func roleCategories() []string {
	list := make([]string, 0, len(jobcategoryenum.Selectable)+1)
	for _, c := range jobcategoryenum.Selectable {
		list = append(list, string(c))
	}

	return append(list, RoleOther)
}

// RateLimitedError means every provider was busy; retry after the given time.
type RateLimitedError struct {
	RetryAfter time.Duration
	Provider   string
}

func (e *RateLimitedError) Error() string {
	return "llm: rate limited by " + e.Provider
}

// JDAnalysis is the structured reading of one job description.
type JDAnalysis struct {
	RoleCategory       string   `json:"roleCategory"`
	MustHaveSkills     []string `json:"mustHaveSkills"`
	NiceToHaveSkills   []string `json:"niceToHaveSkills"`
	Seniority          string   `json:"seniority"`
	Domain             string   `json:"domain"`
	ExperienceMinYears *int     `json:"experienceMinYears"`
	ExperienceMaxYears *int     `json:"experienceMaxYears"`
	Provider           string   `json:"-"`
	Model              string   `json:"-"`
}

// LLM is one provider (requirements "Core Go interfaces").
type LLM interface {
	Name() string
	Configured() bool
	AnalyzeJD(ctx context.Context, jd string) (JDAnalysis, error)
	MapField(ctx context.Context, label string, keys []string) (string, error)
	// Structured asks for one JSON object matching schema and decodes it into out.
	Structured(ctx context.Context, system string, user string, schema map[string]any, out any) error
}

// Embedder turns text into a vector for similarity scoring.
type Embedder interface {
	Configured() bool
	Embed(ctx context.Context, text string) ([]float32, error)
}
