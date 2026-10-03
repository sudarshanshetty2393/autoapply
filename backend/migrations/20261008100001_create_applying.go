package migrations

import (
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/lib/pq"
	"gorm.io/gorm"
)

type ApplyAttempt struct {
	ID              string         `gorm:"primaryKey;type:varchar(32)"`
	CreatedAt       time.Time      `gorm:"not null"`
	UpdatedAt       time.Time      `gorm:"not null"`
	DeletedAt       gorm.DeletedAt `gorm:"index"`
	UserId          string         `gorm:"type:varchar(32);not null;index:idx_attempts_user_started,priority:1"`
	MatchId         string         `gorm:"type:varchar(32);not null;index"`
	JobId           string         `gorm:"type:varchar(32);not null"`
	CompanyId       string         `gorm:"type:varchar(32);not null"`
	ResumeVersionId string         `gorm:"type:varchar(32);not null"`
	ATS             string         `gorm:"column:ats;type:varchar(16);not null"`
	Status          string         `gorm:"type:varchar(16);not null;index"`
	IsDryRun        bool           `gorm:"not null"`
	Manual          bool           `gorm:"not null;default:false"`
	FormURL         string         `gorm:"not null"`
	FinalURL        *string
	Answers         string         `gorm:"type:jsonb;not null;default:'[]'"`
	Notes           pq.StringArray `gorm:"type:text[]"`
	ScreenshotKey   *string
	Error           *string
	StartedAt       time.Time `gorm:"not null;index:idx_attempts_user_started,priority:2"`
	FinishedAt      *time.Time
}

type ContinueItem struct {
	ID              string         `gorm:"primaryKey;type:varchar(32)"`
	CreatedAt       time.Time      `gorm:"not null"`
	UpdatedAt       time.Time      `gorm:"not null"`
	DeletedAt       gorm.DeletedAt `gorm:"index"`
	UserId          string         `gorm:"type:varchar(32);not null;index:idx_continue_user_status,priority:1"`
	MatchId         string         `gorm:"type:varchar(32);not null;index"`
	JobId           string         `gorm:"type:varchar(32);not null;index"`
	CompanyId       string         `gorm:"type:varchar(32);not null"`
	AttemptId       *string        `gorm:"type:varchar(32)"`
	ResumeId        string         `gorm:"type:varchar(32);not null"`
	ResumeVersionId string         `gorm:"type:varchar(32);not null"`
	Reason          string         `gorm:"type:varchar(16);not null"`
	Detail          string         `gorm:"not null;default:''"`
	ApplyURL        string         `gorm:"not null"`
	Answers         string         `gorm:"type:jsonb;not null;default:'[]'"`
	ScreenshotKey   *string
	QuestionIds     pq.StringArray `gorm:"type:text[]"`
	Status          string         `gorm:"type:varchar(16);not null;index:idx_continue_user_status,priority:2"`
	ResolvedAt      *time.Time
}

func (ContinueItem) TableName() string { return "continue_queue" }

type UnansweredQuestion struct {
	ID              string         `gorm:"primaryKey;type:varchar(32)"`
	CreatedAt       time.Time      `gorm:"not null"`
	UpdatedAt       time.Time      `gorm:"not null"`
	DeletedAt       gorm.DeletedAt `gorm:"index"`
	UserId          string         `gorm:"type:varchar(32);not null;uniqueIndex:idx_questions_user_key,where:deleted_at IS NULL"`
	QuestionKey     string         `gorm:"not null;uniqueIndex:idx_questions_user_key,where:deleted_at IS NULL"`
	Label           string         `gorm:"not null"`
	FieldKind       string         `gorm:"type:varchar(16);not null"`
	Options         pq.StringArray `gorm:"type:text[]"`
	Status          string         `gorm:"type:varchar(16);not null;index"`
	AnswerKey       *string        `gorm:"type:varchar(50)"`
	Occurrences     int            `gorm:"not null;default:1"`
	LastJobId       *string        `gorm:"type:varchar(32)"`
	LastCompanyName *string
	AnsweredAt      *time.Time
}

func Migration20261008100001_create_applying() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261008100001_create_applying",
		Migrate: func(tx *gorm.DB) error {
			steps := []func() error{
				func() error { return tx.AutoMigrate(&ApplyAttempt{}, &ContinueItem{}, &UnansweredQuestion{}) },
				func() error { return tx.Exec("ALTER TABLE user_controls ADD COLUMN next_apply_at timestamptz").Error },
				// idempotency: one running attempt per user and job, and never two real submissions
				func() error {
					return tx.Exec(`CREATE UNIQUE INDEX idx_attempts_one_running ON apply_attempts (user_id, job_id)
						WHERE status = 'STARTED' AND deleted_at IS NULL`).Error
				},
				func() error {
					return tx.Exec(`CREATE UNIQUE INDEX idx_attempts_one_submitted ON apply_attempts (user_id, job_id)
						WHERE status = 'DONE' AND NOT is_dry_run AND deleted_at IS NULL`).Error
				},
				func() error {
					return tx.Exec(`CREATE UNIQUE INDEX idx_continue_one_open ON continue_queue (user_id, job_id)
						WHERE status = 'OPEN' AND deleted_at IS NULL`).Error
				},
				func() error { return addUserForeignKey(tx, "apply_attempts") },
				func() error { return addUserForeignKey(tx, "continue_queue") },
				func() error { return addUserForeignKey(tx, "unanswered_questions") },
				func() error {
					return tx.Exec(`ALTER TABLE apply_attempts ADD CONSTRAINT fk_apply_attempts_match
						FOREIGN KEY (match_id) REFERENCES user_job_matches(id) ON DELETE CASCADE`).Error
				},
				func() error {
					return tx.Exec(`ALTER TABLE continue_queue ADD CONSTRAINT fk_continue_queue_match
						FOREIGN KEY (match_id) REFERENCES user_job_matches(id) ON DELETE CASCADE`).Error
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
			if err := tx.Exec("ALTER TABLE user_controls DROP COLUMN IF EXISTS next_apply_at").Error; err != nil {
				return err
			}
			return tx.Migrator().DropTable(&UnansweredQuestion{}, &ContinueItem{}, &ApplyAttempt{})
		},
	}
}
