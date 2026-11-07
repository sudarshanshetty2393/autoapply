package entity

import (
	"github.com/lib/pq"
)

// Profile holds everything an application form can ask (requirements §2.1). One row per user.
type Profile struct {
	BaseModel
	UserId string

	FullName         *string
	ContactEmail     *string
	PhoneCountryCode *string
	PhoneNumber      *string
	DateOfBirth      *string
	Gender           *string

	CurrentCity       *string
	Address           *string
	WillingToRelocate *bool
	PreferredCities   pq.StringArray `gorm:"type:text[]"`

	LinkedinURL   *string
	GithubURL     *string
	PortfolioURL  *string
	LeetcodeURL   *string
	OtherProfiles pq.StringArray `gorm:"type:text[]"`

	Citizenship      *string
	WorkPermitStatus *string
	NeedsSponsorship *bool

	CurrentCompany    *string
	CurrentTitle      *string
	TotalExpMonths    *int
	RelevantExpMonths *int

	CurrentCtcLpa      *float64
	ExpectedCtcLpa     *float64
	NoticePeriodDays   *int
	CanJoinImmediately *bool
	LastWorkingDay     *string

	Degree         *string
	Branch         *string
	College        *string
	University     *string
	GraduationYear *int
	Cgpa           *string
	TenthScore     *string
	TwelfthScore   *string

	Ethnicity        string
	DisabilityStatus string
	VeteranStatus    string
}
