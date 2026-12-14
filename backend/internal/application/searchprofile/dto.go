package searchprofile

import "time"

// Settings: defaults for new profiles and limits, from SEARCH_* env settings.
type Settings struct {
	DefaultName               string
	DefaultJobCategories      []string
	DefaultTargetRoles        []string
	DefaultExcludedTitleWords []string
	DefaultMinCtcLpa          float64
	DefaultUnknownSalaryRule  string
	DefaultExperienceBand     string
	DefaultPlaces             []string
	DefaultWorkModes          []string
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
// maxCtcLpa 0 means "no maximum". jobCategories are picked from the fixed list (see validate.go).
type SearchProfileRequest struct {
	Name               *string   `json:"name,omitempty" extensions:"x-nullable"`
	IsEnabled          *bool     `json:"isEnabled,omitempty" extensions:"x-nullable"`
	JobCategories      *[]string `json:"jobCategories,omitempty" extensions:"x-nullable"`
	TargetRoles        *[]string `json:"targetRoles,omitempty" extensions:"x-nullable"`
	ExcludedTitleWords *[]string `json:"excludedTitleWords,omitempty" extensions:"x-nullable"`
	MinCtcLpa          *float64  `json:"minCtcLpa,omitempty" extensions:"x-nullable"`
	MaxCtcLpa          *float64  `json:"maxCtcLpa,omitempty" extensions:"x-nullable"`
	UnknownSalaryRule  *string   `json:"unknownSalaryRule,omitempty" extensions:"x-nullable"`
	ExperienceMinYears *int      `json:"experienceMinYears,omitempty" extensions:"x-nullable"`
	ExperienceMaxYears *int      `json:"experienceMaxYears,omitempty" extensions:"x-nullable"`
	ExperienceBand     *string   `json:"experienceBand,omitempty" extensions:"x-nullable"` // "" clears it (a range set by hand)
	IncludeInternships *bool     `json:"includeInternships,omitempty" extensions:"x-nullable"`
	Places             *[]string `json:"places,omitempty" extensions:"x-nullable"`
	WorkModes          *[]string `json:"workModes,omitempty" extensions:"x-nullable"`
	Tier1CompanyIds    *[]string `json:"tier1CompanyIds,omitempty" extensions:"x-nullable"`
	Tier2CompanyIds    *[]string `json:"tier2CompanyIds,omitempty" extensions:"x-nullable"`
	Tier3CompanyIds    *[]string `json:"tier3CompanyIds,omitempty" extensions:"x-nullable"`
	BlockedCompanyIds  *[]string `json:"blockedCompanyIds,omitempty" extensions:"x-nullable"`
	CompanyTypes       *[]string `json:"companyTypes,omitempty" extensions:"x-nullable"`
	RequiredSkills     *[]string `json:"requiredSkills,omitempty" extensions:"x-nullable"`
	ExcludedSkills     *[]string `json:"excludedSkills,omitempty" extensions:"x-nullable"`
	FreshnessDays      *int      `json:"freshnessDays,omitempty" extensions:"x-nullable"`
	ApplyMode          *string   `json:"applyMode,omitempty" extensions:"x-nullable"`
	AutoApplyMinScore  *int      `json:"autoApplyMinScore,omitempty" extensions:"x-nullable"`
	MinMatchScore      *int      `json:"minMatchScore,omitempty" extensions:"x-nullable"`
	Weights            *Weights  `json:"weights,omitempty" extensions:"x-nullable"`
}

type SearchProfileResponse struct {
	Id                 string    `json:"id"`
	Name               string    `json:"name"`
	IsEnabled          bool      `json:"isEnabled"`
	JobCategories      []string  `json:"jobCategories"`
	TargetRoles        []string  `json:"targetRoles"`
	ExcludedTitleWords []string  `json:"excludedTitleWords"`
	MinCtcLpa          float64   `json:"minCtcLpa"`
	MaxCtcLpa          *float64  `json:"maxCtcLpa" extensions:"x-nullable"`
	UnknownSalaryRule  string    `json:"unknownSalaryRule"`
	ExperienceMinYears int       `json:"experienceMinYears"`
	ExperienceMaxYears int       `json:"experienceMaxYears"`
	ExperienceBand     *string   `json:"experienceBand" extensions:"x-nullable"`
	IncludeInternships bool      `json:"includeInternships"`
	Places             []string  `json:"places"`
	WorkModes          []string  `json:"workModes"`
	Tier1CompanyIds    []string  `json:"tier1CompanyIds"`
	Tier2CompanyIds    []string  `json:"tier2CompanyIds"`
	Tier3CompanyIds    []string  `json:"tier3CompanyIds"`
	BlockedCompanyIds  []string  `json:"blockedCompanyIds"`
	CompanyTypes       []string  `json:"companyTypes"`
	RequiredSkills     []string  `json:"requiredSkills"`
	ExcludedSkills     []string  `json:"excludedSkills"`
	FreshnessDays      int       `json:"freshnessDays"`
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

// SearchOptionsResponse lists what a search can pick from: Indian cities, countries and experience bands.
type SearchOptionsResponse struct {
	Cities    []CityOption    `json:"cities"`
	Countries []CountryOption `json:"countries"`
	Bands     []BandOption    `json:"bands"`
	// Defaults are what a new search starts with (SEARCH_DEFAULT*), for forms that build one before saving
	Defaults SearchDefaults `json:"defaults"`
}

type SearchDefaults struct {
	JobCategories []string `json:"jobCategories"`
	Places        []string `json:"places"`
	WorkModes     []string `json:"workModes"`
}

type CityOption struct {
	Key   string `json:"key"`
	Name  string `json:"name"`
	State string `json:"state"`
}

type CountryOption struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type BandOption struct {
	Band     string `json:"band"`
	MinYears int    `json:"minYears"`
	MaxYears int    `json:"maxYears"`
}
