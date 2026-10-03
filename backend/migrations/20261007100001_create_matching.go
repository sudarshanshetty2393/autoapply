package migrations

import (
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/lib/pq"
	"gorm.io/gorm"
)

type JDAnalysis struct {
	ID                 string         `gorm:"primaryKey;type:varchar(32)"`
	CreatedAt          time.Time      `gorm:"not null"`
	UpdatedAt          time.Time      `gorm:"not null"`
	DeletedAt          gorm.DeletedAt `gorm:"index"`
	JdHash             string         `gorm:"type:char(64);not null;uniqueIndex:idx_jd_analyses_hash"`
	RoleCategory       string         `gorm:"type:varchar(16);not null"`
	MustHaveSkills     pq.StringArray `gorm:"type:text[]"`
	NiceToHaveSkills   pq.StringArray `gorm:"type:text[]"`
	Seniority          string         `gorm:"type:varchar(16);not null"`
	Domain             string         `gorm:"not null;default:''"`
	ExperienceMinYears *int
	ExperienceMaxYears *int
	Provider           string `gorm:"type:varchar(16);not null"`
	Model              string `gorm:"type:varchar(80);not null"`
}

func (JDAnalysis) TableName() string { return "jd_analyses" }

type SalaryBand struct {
	ID        string         `gorm:"primaryKey;type:varchar(32)"`
	CreatedAt time.Time      `gorm:"not null"`
	UpdatedAt time.Time      `gorm:"not null"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
	CompanyId string         `gorm:"type:varchar(32);not null;index"`
	Level     string         `gorm:"type:varchar(16);not null"`
	MinLpa    float64        `gorm:"type:numeric(8,2);not null"`
	MaxLpa    float64        `gorm:"type:numeric(8,2);not null"`
	Source    string         `gorm:"type:varchar(16);not null"`
	UserId    *string        `gorm:"type:varchar(32)"`
}

type UserJobMatch struct {
	ID              string         `gorm:"primaryKey;type:varchar(32)"`
	CreatedAt       time.Time      `gorm:"not null"`
	UpdatedAt       time.Time      `gorm:"not null"`
	DeletedAt       gorm.DeletedAt `gorm:"index"`
	UserId          string         `gorm:"type:varchar(32);not null;uniqueIndex:idx_matches_user_job,where:deleted_at IS NULL;index:idx_matches_queue,priority:1"` //nolint:lll // gorm tag
	JobId           string         `gorm:"type:varchar(32);not null;uniqueIndex:idx_matches_user_job,where:deleted_at IS NULL;index"`
	CompanyId       string         `gorm:"type:varchar(32);not null"`
	SearchProfileId string         `gorm:"type:varchar(32);not null"`
	ResumeId        string         `gorm:"type:varchar(32);not null"`
	ResumeVersionId string         `gorm:"type:varchar(32);not null"`
	Score           float64        `gorm:"type:numeric(5,1);not null"`
	ScoreBreakdown  string         `gorm:"type:jsonb;not null;default:'{}'"`
	MissingSkills   pq.StringArray `gorm:"type:text[]"`
	Reason          string         `gorm:"not null"`
	Tier            int            `gorm:"not null"`
	Status          string         `gorm:"type:varchar(16);not null;index:idx_matches_queue,priority:2"`
	DedupHash       string         `gorm:"type:char(64);not null"`
	JobPostedAt     *time.Time
	CtcEstimateLpa  *float64 `gorm:"type:numeric(8,2)"`
	CtcSource       string   `gorm:"type:varchar(16);not null"`
	StatusReason    *string
}

type SkippedJob struct {
	ID              string         `gorm:"primaryKey;type:varchar(32)"`
	CreatedAt       time.Time      `gorm:"not null"`
	UpdatedAt       time.Time      `gorm:"not null"`
	DeletedAt       gorm.DeletedAt `gorm:"index"`
	UserId          string         `gorm:"type:varchar(32);not null;uniqueIndex:idx_skipped_user_job_profile"`
	JobId           string         `gorm:"type:varchar(32);not null;uniqueIndex:idx_skipped_user_job_profile"`
	SearchProfileId string         `gorm:"type:varchar(32);not null;uniqueIndex:idx_skipped_user_job_profile"`
	Stage           string         `gorm:"type:varchar(16);not null;index"`
	Reason          string         `gorm:"not null"`
}

func Migration20261007100001_create_matching() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261007100001_create_matching",
		Migrate: func(tx *gorm.DB) error {
			steps := []func() error{
				func() error { return tx.Exec("CREATE EXTENSION IF NOT EXISTS vector").Error },
				func() error { return tx.AutoMigrate(&JDAnalysis{}, &SalaryBand{}, &UserJobMatch{}, &SkippedJob{}) },
				// dimensions are left open so the embedding model can change via env
				func() error { return tx.Exec("ALTER TABLE jd_analyses ADD COLUMN embedding vector").Error },
				func() error { return tx.Exec("ALTER TABLE resume_versions ADD COLUMN embedding vector").Error },
				func() error {
					return tx.Exec(`CREATE UNIQUE INDEX idx_salary_bands_company_level_user
						ON salary_bands (company_id, level, COALESCE(user_id, '')) WHERE deleted_at IS NULL`).Error
				},
				func() error { return addUserForeignKey(tx, "user_job_matches") },
				func() error { return addUserForeignKey(tx, "skipped_jobs") },
				func() error {
					return tx.Exec(`ALTER TABLE user_job_matches ADD CONSTRAINT fk_user_job_matches_job
						FOREIGN KEY (job_id) REFERENCES jobs(id) ON DELETE CASCADE`).Error
				},
				func() error {
					return tx.Exec(`ALTER TABLE skipped_jobs ADD CONSTRAINT fk_skipped_jobs_job
						FOREIGN KEY (job_id) REFERENCES jobs(id) ON DELETE CASCADE`).Error
				},
				func() error {
					return tx.Exec(`ALTER TABLE salary_bands ADD CONSTRAINT fk_salary_bands_company
						FOREIGN KEY (company_id) REFERENCES companies(id) ON DELETE CASCADE`).Error
				},
			}
			for _, step := range steps {
				if err := step(); err != nil {
					return err
				}
			}
			return nil
		},
		Rollback: func(tx *gorm.DB) error {
			if err := tx.Exec("ALTER TABLE resume_versions DROP COLUMN IF EXISTS embedding").Error; err != nil {
				return err
			}
			return tx.Migrator().DropTable(&SkippedJob{}, &UserJobMatch{}, &SalaryBand{}, &JDAnalysis{})
		},
	}
}
