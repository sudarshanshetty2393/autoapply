package entity

import (
	"github.com/lib/pq"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/applymodeenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/unknownsalaryenum"
)

// SearchProfile is one set of job-search settings (requirements §3). A user can have several.
type SearchProfile struct {
	BaseModel
	UserId             string
	Name               string
	IsEnabled          bool
	TargetRoles        pq.StringArray `gorm:"type:text[]"`
	ExcludedTitleWords pq.StringArray `gorm:"type:text[]"`
	MinCtcLpa          float64
	MaxCtcLpa          *float64
	UnknownSalaryRule  unknownsalaryenum.UnknownSalaryRule
	ExperienceMinYears int
	ExperienceMaxYears int
	Locations          pq.StringArray `gorm:"type:text[]"`
	WorkModes          pq.StringArray `gorm:"type:text[]"`
	Tier1CompanyIds    pq.StringArray `gorm:"type:text[]"`
	Tier2CompanyIds    pq.StringArray `gorm:"type:text[]"`
	Tier3CompanyIds    pq.StringArray `gorm:"type:text[]"`
	BlockedCompanyIds  pq.StringArray `gorm:"type:text[]"`
	CompanyTypes       pq.StringArray `gorm:"type:text[]"`
	RequiredSkills     pq.StringArray `gorm:"type:text[]"`
	ExcludedSkills     pq.StringArray `gorm:"type:text[]"`
	FreshnessDays      int
	Sources            pq.StringArray `gorm:"type:text[]"`
	ApplyMode          applymodeenum.ApplyMode
	AutoApplyMinScore  int
	MinMatchScore      int
	WeightRole         int
	WeightMustHave     int
	WeightNiceToHave   int
	WeightSimilarity   int
}
