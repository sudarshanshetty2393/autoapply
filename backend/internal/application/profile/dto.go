package profile

import "time"

// ProfileRequest saves the sections it contains; sections left out are not changed.
// Inside a section that is sent, every field is replaced (a missing field clears it).
type ProfileRequest struct {
	Personal          *PersonalSection          `json:"personal"`
	Location          *LocationSection          `json:"location"`
	Links             *LinksSection             `json:"links"`
	WorkAuthorization *WorkAuthorizationSection `json:"workAuthorization"`
	Employment        *EmploymentSection        `json:"employment"`
	Compensation      *CompensationSection      `json:"compensation"`
	Education         *EducationSection         `json:"education"`
	Diversity         *DiversitySection         `json:"diversity"`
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
	UpdatedAt         *time.Time               `json:"updatedAt"`
}

type PersonalSection struct {
	FullName    *string `json:"fullName" validate:"omitempty,max=120"`
	Email       *string `json:"email" validate:"omitempty,email"`
	Phone       *Phone  `json:"phone"`
	DateOfBirth *string `json:"dateOfBirth" validate:"omitempty,datetime=2006-01-02"`
	Gender      *string `json:"gender" validate:"omitempty,oneof=MALE FEMALE NON_BINARY OTHER PREFER_NOT_TO_SAY"`
}

type Phone struct {
	CountryCode string `json:"countryCode" validate:"required,startswith=+,max=5"`
	Number      string `json:"number" validate:"required,numeric,min=6,max=15"`
}

type LocationSection struct {
	CurrentCity       *string  `json:"currentCity" validate:"omitempty,max=80"`
	Address           *string  `json:"address" validate:"omitempty,max=300"`
	WillingToRelocate *bool    `json:"willingToRelocate"`
	PreferredCities   []string `json:"preferredCities" validate:"max=20,dive,min=1,max=80"`
}

type LinksSection struct {
	Linkedin      *string  `json:"linkedin" validate:"omitempty,url"`
	Github        *string  `json:"github" validate:"omitempty,url"`
	Portfolio     *string  `json:"portfolio" validate:"omitempty,url"`
	Leetcode      *string  `json:"leetcode" validate:"omitempty,url"`
	OtherProfiles []string `json:"otherProfiles" validate:"max=10,dive,url"`
}

type WorkAuthorizationSection struct {
	Citizenship      *string `json:"citizenship" validate:"omitempty,max=60"`
	WorkPermitStatus *string `json:"workPermitStatus" validate:"omitempty,max=60"`
	NeedsSponsorship *bool   `json:"needsSponsorship"`
}

type EmploymentSection struct {
	CurrentCompany     *string     `json:"currentCompany" validate:"omitempty,max=100"`
	CurrentTitle       *string     `json:"currentTitle" validate:"omitempty,max=100"`
	TotalExperience    *Experience `json:"totalExperience"`
	RelevantExperience *Experience `json:"relevantExperience"`
}

type Experience struct {
	Years  int `json:"years" validate:"gte=0,lte=60"`
	Months int `json:"months" validate:"gte=0,lte=11"`
}

type CompensationSection struct {
	CurrentCtcLpa      *float64 `json:"currentCtcLpa" validate:"omitempty,gte=0,lte=1000"`
	ExpectedCtcLpa     *float64 `json:"expectedCtcLpa" validate:"omitempty,gte=0,lte=1000"`
	NoticePeriodDays   *int     `json:"noticePeriodDays" validate:"omitempty,gte=0,lte=365"`
	CanJoinImmediately *bool    `json:"canJoinImmediately"`
	LastWorkingDay     *string  `json:"lastWorkingDay" validate:"omitempty,datetime=2006-01-02"`
}

type EducationSection struct {
	Degree         *string `json:"degree" validate:"omitempty,max=80"`
	Branch         *string `json:"branch" validate:"omitempty,max=80"`
	College        *string `json:"college" validate:"omitempty,max=150"`
	GraduationYear *int    `json:"graduationYear" validate:"omitempty,gte=1970,lte=2100"`
	Cgpa           *string `json:"cgpa" validate:"omitempty,max=16"`
	TenthScore     *string `json:"tenthScore" validate:"omitempty,max=16"`
	TwelfthScore   *string `json:"twelfthScore" validate:"omitempty,max=16"`
}

type DiversitySection struct {
	Ethnicity        *string `json:"ethnicity" validate:"omitempty,max=40"`
	DisabilityStatus *string `json:"disabilityStatus" validate:"omitempty,max=40"`
	VeteranStatus    *string `json:"veteranStatus" validate:"omitempty,max=40"`
}
