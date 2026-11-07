package profile

import "time"

// ProfileRequest saves the sections it contains; sections left out are not changed.
// Inside a section that is sent, every field is replaced (a missing field clears it).
type ProfileRequest struct {
	Personal          *PersonalSection          `json:"personal,omitempty" extensions:"x-nullable"`
	Location          *LocationSection          `json:"location,omitempty" extensions:"x-nullable"`
	Links             *LinksSection             `json:"links,omitempty" extensions:"x-nullable"`
	WorkAuthorization *WorkAuthorizationSection `json:"workAuthorization,omitempty" extensions:"x-nullable"`
	Employment        *EmploymentSection        `json:"employment,omitempty" extensions:"x-nullable"`
	Compensation      *CompensationSection      `json:"compensation,omitempty" extensions:"x-nullable"`
	Education         *EducationSection         `json:"education,omitempty" extensions:"x-nullable"`
	Diversity         *DiversitySection         `json:"diversity,omitempty" extensions:"x-nullable"`
}

type ProfileResponse struct {
	Personal          PersonalSection          `json:"personal"`
	Location          LocationSection          `json:"location"`
	Links             LinksSection             `json:"links"`
	WorkAuthorization WorkAuthorizationSection `json:"workAuthorization"`
	Employment        EmploymentSection        `json:"employment"`
	Compensation      CompensationSection      `json:"compensation"`
	Education         EducationSection         `json:"education"`
	Diversity         DiversitySection         `json:"diversity"`
	UpdatedAt         *time.Time               `json:"updatedAt" extensions:"x-nullable"`
}

type PersonalSection struct {
	FullName    *string `json:"fullName" validate:"omitempty,max=120" extensions:"x-nullable"`
	Email       *string `json:"email" validate:"omitempty,email" extensions:"x-nullable"`
	Phone       *Phone  `json:"phone" extensions:"x-nullable"`
	DateOfBirth *string `json:"dateOfBirth" validate:"omitempty,datetime=2006-01-02" extensions:"x-nullable"`
	Gender      *string `json:"gender" validate:"omitempty,oneof=MALE FEMALE NON_BINARY OTHER PREFER_NOT_TO_SAY" extensions:"x-nullable"`
}

type Phone struct {
	CountryCode string `json:"countryCode" validate:"required,startswith=+,max=5"`
	Number      string `json:"number" validate:"required,numeric,min=6,max=15"`
}

type LocationSection struct {
	CurrentCity       *string  `json:"currentCity" validate:"omitempty,max=80" extensions:"x-nullable"`
	Address           *string  `json:"address" validate:"omitempty,max=300" extensions:"x-nullable"`
	WillingToRelocate *bool    `json:"willingToRelocate" extensions:"x-nullable"`
	PreferredCities   []string `json:"preferredCities" validate:"max=20,dive,min=1,max=80"`
}

type LinksSection struct {
	Linkedin      *string  `json:"linkedin" validate:"omitempty,url" extensions:"x-nullable"`
	Github        *string  `json:"github" validate:"omitempty,url" extensions:"x-nullable"`
	Portfolio     *string  `json:"portfolio" validate:"omitempty,url" extensions:"x-nullable"`
	Leetcode      *string  `json:"leetcode" validate:"omitempty,url" extensions:"x-nullable"`
	OtherProfiles []string `json:"otherProfiles" validate:"max=10,dive,url"`
}

type WorkAuthorizationSection struct {
	Citizenship      *string `json:"citizenship" validate:"omitempty,max=60" extensions:"x-nullable"`
	WorkPermitStatus *string `json:"workPermitStatus" validate:"omitempty,max=60" extensions:"x-nullable"`
	NeedsSponsorship *bool   `json:"needsSponsorship" extensions:"x-nullable"`
}

type EmploymentSection struct {
	CurrentCompany     *string     `json:"currentCompany" validate:"omitempty,max=100" extensions:"x-nullable"`
	CurrentTitle       *string     `json:"currentTitle" validate:"omitempty,max=100" extensions:"x-nullable"`
	TotalExperience    *Experience `json:"totalExperience" extensions:"x-nullable"`
	RelevantExperience *Experience `json:"relevantExperience" extensions:"x-nullable"`
}

type Experience struct {
	Years  int `json:"years" validate:"gte=0,lte=60"`
	Months int `json:"months" validate:"gte=0,lte=11"`
}

type CompensationSection struct {
	CurrentCtcLpa      *float64 `json:"currentCtcLpa" validate:"omitempty,gte=0,lte=1000" extensions:"x-nullable"`
	ExpectedCtcLpa     *float64 `json:"expectedCtcLpa" validate:"omitempty,gte=0,lte=1000" extensions:"x-nullable"`
	NoticePeriodDays   *int     `json:"noticePeriodDays" validate:"omitempty,gte=0,lte=365" extensions:"x-nullable"`
	CanJoinImmediately *bool    `json:"canJoinImmediately" extensions:"x-nullable"`
	LastWorkingDay     *string  `json:"lastWorkingDay" validate:"omitempty,datetime=2006-01-02" extensions:"x-nullable"`
}

type EducationSection struct {
	Degree         *string `json:"degree" validate:"omitempty,max=80" extensions:"x-nullable"`
	Branch         *string `json:"branch" validate:"omitempty,max=80" extensions:"x-nullable"`
	College        *string `json:"college" validate:"omitempty,max=150" extensions:"x-nullable"`
	University     *string `json:"university" validate:"omitempty,max=150" extensions:"x-nullable"`
	GraduationYear *int    `json:"graduationYear" validate:"omitempty,gte=1970,lte=2100" extensions:"x-nullable"`
	Cgpa           *string `json:"cgpa" validate:"omitempty,max=16" extensions:"x-nullable"`
	TenthScore     *string `json:"tenthScore" validate:"omitempty,max=16" extensions:"x-nullable"`
	TwelfthScore   *string `json:"twelfthScore" validate:"omitempty,max=16" extensions:"x-nullable"`
}

type DiversitySection struct {
	Ethnicity        *string `json:"ethnicity" validate:"omitempty,max=40" extensions:"x-nullable"`
	DisabilityStatus *string `json:"disabilityStatus" validate:"omitempty,max=40" extensions:"x-nullable"`
	VeteranStatus    *string `json:"veteranStatus" validate:"omitempty,max=40" extensions:"x-nullable"`
}
