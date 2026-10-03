package migrations

import (
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/lib/pq"
	"gorm.io/gorm"
)

type Profile struct {
	ID        string         `gorm:"primaryKey;type:varchar(32)"`
	CreatedAt time.Time      `gorm:"not null"`
	UpdatedAt time.Time      `gorm:"not null"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
	UserId    string         `gorm:"type:varchar(32);not null;uniqueIndex:idx_profiles_user"`

	FullName         *string
	ContactEmail     *string
	PhoneCountryCode *string `gorm:"type:varchar(8)"`
	PhoneNumber      *string `gorm:"type:varchar(20)"`
	DateOfBirth      *string `gorm:"type:varchar(10)"`
	Gender           *string `gorm:"type:varchar(24)"`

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

	CurrentCtcLpa      *float64 `gorm:"type:numeric(8,2)"`
	ExpectedCtcLpa     *float64 `gorm:"type:numeric(8,2)"`
	NoticePeriodDays   *int
	CanJoinImmediately *bool
	LastWorkingDay     *string `gorm:"type:varchar(10)"`

	Degree         *string
	Branch         *string
	College        *string
	GraduationYear *int
	Cgpa           *string `gorm:"type:varchar(16)"`
	TenthScore     *string `gorm:"type:varchar(16)"`
	TwelfthScore   *string `gorm:"type:varchar(16)"`

	Ethnicity        string `gorm:"type:varchar(40);not null;default:'PREFER_NOT_TO_SAY'"`
	DisabilityStatus string `gorm:"type:varchar(40);not null;default:'PREFER_NOT_TO_SAY'"`
	VeteranStatus    string `gorm:"type:varchar(40);not null;default:'PREFER_NOT_TO_SAY'"`
}

func Migration20261004100001_create_profiles() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261004100001_create_profiles",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&Profile{}); err != nil {
				return err
			}
			return addUserForeignKey(tx, "profiles")
		},
		Rollback: func(tx *gorm.DB) error {
			return tx.Migrator().DropTable(&Profile{})
		},
	}
}
