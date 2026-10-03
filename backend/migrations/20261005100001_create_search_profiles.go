package migrations

import (
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/lib/pq"
	"gorm.io/gorm"
)

type SearchProfile struct {
	ID                 string         `gorm:"primaryKey;type:varchar(32)"`
	CreatedAt          time.Time      `gorm:"not null"`
	UpdatedAt          time.Time      `gorm:"not null"`
	DeletedAt          gorm.DeletedAt `gorm:"index"`
	UserId             string         `gorm:"type:varchar(32);not null;index"`
	Name               string         `gorm:"not null"`
	IsEnabled          bool           `gorm:"not null;default:true"`
	TargetRoles        pq.StringArray `gorm:"type:text[]"`
	ExcludedTitleWords pq.StringArray `gorm:"type:text[]"`
	MinCtcLpa          float64        `gorm:"type:numeric(8,2);not null;default:0"`
	MaxCtcLpa          *float64       `gorm:"type:numeric(8,2)"`
	UnknownSalaryRule  string         `gorm:"type:varchar(16);not null"`
	ExperienceMinYears int            `gorm:"not null;default:0"`
	ExperienceMaxYears int            `gorm:"not null;default:40"`
	Locations          pq.StringArray `gorm:"type:text[]"`
	WorkModes          pq.StringArray `gorm:"type:text[]"`
	Tier1CompanyIds    pq.StringArray `gorm:"type:text[]"`
	Tier2CompanyIds    pq.StringArray `gorm:"type:text[]"`
	Tier3CompanyIds    pq.StringArray `gorm:"type:text[]"`
	BlockedCompanyIds  pq.StringArray `gorm:"type:text[]"`
	CompanyTypes       pq.StringArray `gorm:"type:text[]"`
	RequiredSkills     pq.StringArray `gorm:"type:text[]"`
	ExcludedSkills     pq.StringArray `gorm:"type:text[]"`
	FreshnessDays      int            `gorm:"not null"`
	Sources            pq.StringArray `gorm:"type:text[]"`
	ApplyMode          string         `gorm:"type:varchar(24);not null"`
	AutoApplyMinScore  int            `gorm:"not null"`
	MinMatchScore      int            `gorm:"not null"`
	WeightRole         int            `gorm:"not null"`
	WeightMustHave     int            `gorm:"not null"`
	WeightNiceToHave   int            `gorm:"not null"`
	WeightSimilarity   int            `gorm:"not null"`
}

type UserControls struct {
	ID                     string         `gorm:"primaryKey;type:varchar(32)"`
	CreatedAt              time.Time      `gorm:"not null"`
	UpdatedAt              time.Time      `gorm:"not null"`
	DeletedAt              gorm.DeletedAt `gorm:"index"`
	UserId                 string         `gorm:"type:varchar(32);not null;uniqueIndex:idx_user_controls_user"`
	State                  string         `gorm:"type:varchar(16);not null;check:chk_user_controls_state,state IN ('RUNNING','PAUSED','STOPPED')"` //nolint:lll // gorm tag
	PauseUntil             *time.Time
	StateReason            *string
	DryRun                 bool   `gorm:"not null;default:true"`
	DailyLimit             int    `gorm:"not null"`
	PerCompanyMonthlyLimit int    `gorm:"not null"`
	MaxPerHour             int    `gorm:"not null"`
	ActiveHoursStart       string `gorm:"type:varchar(5);not null"`
	ActiveHoursEnd         string `gorm:"type:varchar(5);not null"`
	Timezone               string `gorm:"type:varchar(64);not null"`
	RunEveryHours          int    `gorm:"not null"`
	AutoStopAfterTotal     *int
	AutoStopOnOffer        bool `gorm:"not null;default:false"`
	LastRunStartedAt       *time.Time
}

func (UserControls) TableName() string { return "user_controls" }

func Migration20261005100001_create_search_profiles() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261005100001_create_search_profiles",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&SearchProfile{}, &UserControls{}); err != nil {
				return err
			}
			if err := addUserForeignKey(tx, "search_profiles"); err != nil {
				return err
			}
			return addUserForeignKey(tx, "user_controls")
		},
		Rollback: func(tx *gorm.DB) error {
			return tx.Migrator().DropTable(&UserControls{}, &SearchProfile{})
		},
	}
}
