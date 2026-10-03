package searchprofile

import "time"

// Settings: defaults for new profiles and limits, from SEARCH_* env settings.
type Settings struct {
	DefaultName               string
	DefaultTargetRoles        []string
	DefaultExcludedTitleWords []string
	DefaultMinCtcLpa          float64
	DefaultUnknownSalaryRule  string
	DefaultExperienceMinYears int
	DefaultExperienceMaxYears int
	DefaultLocations          []string
	DefaultWorkModes          []string
	DefaultSources            []string
	DefaultFreshnessDays      int
	DefaultApplyMode          string
	DefaultAutoApplyMinScore  int
	DefaultMinMatchScore      int
	DefaultWeights            Weights
	MaxSearchProfiles         int
	MaxListItems              int
	MaxFreshnessDays          int
}

type Weights struct {
	Role       int `json:"role"`
	MustHave   int `json:"mustHave"`
	NiceToHave int `json:"niceToHave"`
	Similarity int `json:"similarity"`
}

// SearchProfileRequest creates or updates a profile. Every field is optional: new
// profiles start from the env defaults, updates change only the fields sent.
// maxCtcLpa 0 means "no maximum".
type SearchProfileRequest struct {
	Name               *string   `json:"name"`
	IsEnabled          *bool     `json:"isEnabled"`
	TargetRoles        *[]string `json:"targetRoles"`
	ExcludedTitleWords *[]string `json:"excludedTitleWords"`
	MinCtcLpa          *float64  `json:"minCtcLpa"`
	MaxCtcLpa          *float64  `json:"maxCtcLpa"`
	UnknownSalaryRule  *string   `json:"unknownSalaryRule"`
	ExperienceMinYears *int      `json:"experienceMinYears"`
	ExperienceMaxYears *int      `json:"experienceMaxYears"`
	Locations          *[]string `json:"locations"`
	WorkModes          *[]string `json:"workModes"`
	Tier1CompanyIds    *[]string `json:"tier1CompanyIds"`
	Tier2CompanyIds    *[]string `json:"tier2CompanyIds"`
	Tier3CompanyIds    *[]string `json:"tier3CompanyIds"`
	BlockedCompanyIds  *[]string `json:"blockedCompanyIds"`
	CompanyTypes       *[]string `json:"companyTypes"`
	RequiredSkills     *[]string `json:"requiredSkills"`
	ExcludedSkills     *[]string `json:"excludedSkills"`
	FreshnessDays      *int      `json:"freshnessDays"`
	Sources            *[]string `json:"sources"`
	ApplyMode          *string   `json:"applyMode"`
	AutoApplyMinScore  *int      `json:"autoApplyMinScore"`
	MinMatchScore      *int      `json:"minMatchScore"`
	Weights            *Weights  `json:"weights"`
}

type SearchProfileResponse struct {
	Id                 string    `json:"id"`
	Name               string    `json:"name"`
	IsEnabled          bool      `json:"isEnabled"`
	TargetRoles        []string  `json:"targetRoles"`
	ExcludedTitleWords []string  `json:"excludedTitleWords"`
	MinCtcLpa          float64   `json:"minCtcLpa"`
	MaxCtcLpa          *float64  `json:"maxCtcLpa"`
	UnknownSalaryRule  string    `json:"unknownSalaryRule"`
	ExperienceMinYears int       `json:"experienceMinYears"`
	ExperienceMaxYears int       `json:"experienceMaxYears"`
	Locations          []string  `json:"locations"`
	WorkModes          []string  `json:"workModes"`
	Tier1CompanyIds    []string  `json:"tier1CompanyIds"`
	Tier2CompanyIds    []string  `json:"tier2CompanyIds"`
	Tier3CompanyIds    []string  `json:"tier3CompanyIds"`
	BlockedCompanyIds  []string  `json:"blockedCompanyIds"`
	CompanyTypes       []string  `json:"companyTypes"`
	RequiredSkills     []string  `json:"requiredSkills"`
	ExcludedSkills     []string  `json:"excludedSkills"`
	FreshnessDays      int       `json:"freshnessDays"`
	Sources            []string  `json:"sources"`
	ApplyMode          string    `json:"applyMode"`
	AutoApplyMinScore  int       `json:"autoApplyMinScore"`
	MinMatchScore      int       `json:"minMatchScore"`
	Weights            Weights   `json:"weights"`
	CreatedAt          time.Time `json:"createdAt"`
	UpdatedAt          time.Time `json:"updatedAt"`
}

type MessageResponse struct {
	Message string `json:"message"`
}
