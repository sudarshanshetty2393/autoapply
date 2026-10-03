package migrations

import (
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/lib/pq"
	"gorm.io/gorm"
)

type Resume struct {
	ID                string         `gorm:"primaryKey;type:varchar(32)"`
	CreatedAt         time.Time      `gorm:"not null"`
	UpdatedAt         time.Time      `gorm:"not null"`
	DeletedAt         gorm.DeletedAt `gorm:"index"`
	UserId            string         `gorm:"type:varchar(32);not null;index"`
	Name              string         `gorm:"not null"`
	RoleTags          pq.StringArray `gorm:"type:text[]"`
	Skills            pq.StringArray `gorm:"type:text[]"`
	IsDefault         bool           `gorm:"not null;default:false"`
	IsActive          bool           `gorm:"not null;default:false"`
	State             string         `gorm:"type:varchar(16);not null;check:chk_resumes_state,state IN ('DRAFT','CONFIRMED')"`
	CurrentVersionId  *string        `gorm:"type:varchar(32)"`
	DraftVersionId    *string        `gorm:"type:varchar(32)"`
	ConfirmedAt       *time.Time
	LockedUntil       *time.Time
	SkillsConfirmedAt *time.Time
}

type ResumeVersion struct {
	ID               string         `gorm:"primaryKey;type:varchar(32)"`
	CreatedAt        time.Time      `gorm:"not null"`
	UpdatedAt        time.Time      `gorm:"not null"`
	DeletedAt        gorm.DeletedAt `gorm:"index"`
	ResumeId         string         `gorm:"type:varchar(32);not null;uniqueIndex:idx_resume_versions_no"`
	UserId           string         `gorm:"type:varchar(32);not null;index"`
	VersionNo        int            `gorm:"not null;uniqueIndex:idx_resume_versions_no"`
	StorageKey       string         `gorm:"not null;uniqueIndex:idx_resume_versions_key"`
	FileName         string         `gorm:"not null"`
	ContentType      string         `gorm:"type:varchar(64);not null"`
	SizeBytes        int64          `gorm:"not null"`
	Sha256           string         `gorm:"type:char(64);not null"`
	Status           string         `gorm:"type:varchar(16);not null;check:chk_resume_versions_status,status IN ('DRAFT','CONFIRMED','SUPERSEDED')"` //nolint:lll // gorm tag
	ExtractionStatus string         `gorm:"type:varchar(16);not null;default:'NOT_STARTED'"`
	ExtractedText    *string
	SuggestedSkills  pq.StringArray `gorm:"type:text[]"`
	ExtractionError  *string
	ExtractedAt      *time.Time
	ConfirmedAt      *time.Time
}

func Migration20261004100004_create_resumes() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261004100004_create_resumes",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&Resume{}, &ResumeVersion{}); err != nil {
				return err
			}
			if err := addUserForeignKey(tx, "resumes"); err != nil {
				return err
			}
			if err := addUserForeignKey(tx, "resume_versions"); err != nil {
				return err
			}
			// versions stay with their resume (soft-deleted resumes keep them for history)
			return tx.Exec(`ALTER TABLE resume_versions ADD CONSTRAINT fk_resume_versions_resume
				FOREIGN KEY (resume_id) REFERENCES resumes(id) ON DELETE CASCADE`).Error
		},
		Rollback: func(tx *gorm.DB) error {
			return tx.Migrator().DropTable(&ResumeVersion{}, &Resume{})
		},
	}
}
