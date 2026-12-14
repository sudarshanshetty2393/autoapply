package entity

import (
	"github.com/lib/pq"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/applymodeenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/experiencebandenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/unknownsalaryenum"
)

// SearchProfile is one set of job-search settings (requirements §3). A user can have several.
type SearchProfile struct {
	BaseModel
	UserId             string
	Name               string
	IsEnabled          bool
	JobCategories      pq.StringArray `gorm:"type:text[]"`
	TargetRoles        pq.StringArray `gorm:"type:text[]"`
	ExcludedTitleWords pq.StringArray `gorm:"type:text[]"`
	MinCtcLpa          float64
	MaxCtcLpa          *float64
	UnknownSalaryRule  unknownsalaryenum.UnknownSalaryRule
	ExperienceBand     *experiencebandenum.ExperienceBand // nil: the years range was set by hand
	ExperienceMinYears int
	ExperienceMaxYears int
	IncludeInternships bool
	Places             pq.StringArray `gorm:"type:text[]"` // place.Wanted tokens; empty means anywhere
	WorkModes          pq.StringArray `gorm:"type:text[]"`
	Tier1CompanyIds    pq.StringArray `gorm:"type:text[]"`
	Tier2CompanyIds    pq.StringArray `gorm:"type:text[]"`
	Tier3CompanyIds    pq.StringArray `gorm:"type:text[]"`
	BlockedCompanyIds  pq.StringArray `gorm:"type:text[]"`
	CompanyTypes       pq.StringArray `gorm:"type:text[]"`
	RequiredSkills     pq.StringArray `gorm:"type:text[]"`
	ExcludedSkills     pq.StringArray `gorm:"type:text[]"`
	FreshnessDays      int
	ApplyMode          applymodeenum.ApplyMode
	AutoApplyMinScore  int
	MinMatchScore      int
	WeightRole         int
	WeightMustHave     int
	WeightNiceToHave   int
	WeightSimilarity   int
}
