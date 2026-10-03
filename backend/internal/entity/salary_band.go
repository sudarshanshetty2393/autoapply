package entity

// SalaryBand is an estimated CTC range (LPA) for a company and level. Shared rows
// (UserId nil) come from the seed file; a user's own row overrides it for them.
type SalaryBand struct {
	BaseModel
	CompanyId string
	Level     string
	MinLpa    float64
	MaxLpa    float64
	Source    string
	UserId    *string
}
