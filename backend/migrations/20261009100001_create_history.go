package migrations

import (
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

type Application struct {
	ID                  string         `gorm:"primaryKey;type:varchar(32)"`
	CreatedAt           time.Time      `gorm:"not null"`
	UpdatedAt           time.Time      `gorm:"not null"`
	DeletedAt           gorm.DeletedAt `gorm:"index"`
	UserId              string         `gorm:"type:varchar(32);not null;index:idx_applications_user_applied,priority:1"`
	MatchId             *string        `gorm:"type:varchar(32);index"`
	JobId               string         `gorm:"type:varchar(32);not null"`
	CompanyId           string         `gorm:"type:varchar(32);not null"`
	AttemptId           *string        `gorm:"type:varchar(32);uniqueIndex:idx_applications_attempt,where:attempt_id IS NOT NULL"`
	ResumeId            string         `gorm:"type:varchar(32);not null"`
	ResumeVersionId     string         `gorm:"type:varchar(32);not null"`
	CompanyName         string         `gorm:"not null"`
	JobTitle            string         `gorm:"not null"`
	Locations           string         `gorm:"not null;default:''"`
	Source              string         `gorm:"type:varchar(16);not null"`
	ApplyURL            string         `gorm:"not null"`
	JdSnapshot          string         `gorm:"type:text;not null"`
	CtcListed           *string
	CtcEstimateLpa      *float64 `gorm:"type:numeric(8,2)"`
	CtcSource           string   `gorm:"type:varchar(16);not null;default:'UNKNOWN'"`
	MatchScore          *float64 `gorm:"type:numeric(5,1)"`
	MatchReason         *string
	Tier                int    `gorm:"not null;default:4"`
	Answers             string `gorm:"type:jsonb;not null;default:'[]'"`
	ScreenshotBeforeKey *string
	ScreenshotAfterKey  *string
	ConfirmationText    *string
	IsDryRun            bool      `gorm:"not null"`
	Origin              string    `gorm:"type:varchar(16);not null"`
	Status              string    `gorm:"type:varchar(16);not null;index"`
	StatusChangedAt     time.Time `gorm:"not null"`
	AppliedAt           time.Time `gorm:"not null;index:idx_applications_user_applied,priority:2"`
}

type ApplicationEvent struct {
	ID            string         `gorm:"primaryKey;type:varchar(32)"`
	CreatedAt     time.Time      `gorm:"not null"`
	UpdatedAt     time.Time      `gorm:"not null"`
	DeletedAt     gorm.DeletedAt `gorm:"index"`
	ApplicationId string         `gorm:"type:varchar(32);not null;index"`
	UserId        string         `gorm:"type:varchar(32);not null"`
	FromStatus    *string        `gorm:"type:varchar(16)"`
	ToStatus      string         `gorm:"type:varchar(16);not null"`
	Note          *string
}

type NotificationSettings struct {
	ID                string         `gorm:"primaryKey;type:varchar(32)"`
	CreatedAt         time.Time      `gorm:"not null"`
	UpdatedAt         time.Time      `gorm:"not null"`
	DeletedAt         gorm.DeletedAt `gorm:"index"`
	UserId            string         `gorm:"type:varchar(32);not null;uniqueIndex"`
	TelegramChatId    *int64
	TelegramUsername  *string
	LinkedAt          *time.Time
	LinkCodeHash      *string `gorm:"type:char(64);index"`
	LinkCodeExpiresAt *time.Time
	DailySummary      bool    `gorm:"not null"`
	SummaryHour       int     `gorm:"not null"`
	OnApplied         bool    `gorm:"not null"`
	OnQueue           bool    `gorm:"not null"`
	OnFailure         bool    `gorm:"not null"`
	LastSummaryDate   *string `gorm:"type:varchar(10)"`
}

type Notification struct {
	ID        string         `gorm:"primaryKey;type:varchar(32)"`
	CreatedAt time.Time      `gorm:"not null"`
	UpdatedAt time.Time      `gorm:"not null"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
	UserId    string         `gorm:"type:varchar(32);not null;index"`
	Channel   string         `gorm:"type:varchar(16);not null"`
	Kind      string         `gorm:"type:varchar(16);not null"`
	Text      string         `gorm:"type:text;not null"`
	Status    string         `gorm:"type:varchar(16);not null"`
	Error     *string
	SentAt    *time.Time
}

type ExtensionToken struct {
	ID         string         `gorm:"primaryKey;type:varchar(32)"`
	CreatedAt  time.Time      `gorm:"not null"`
	UpdatedAt  time.Time      `gorm:"not null"`
	DeletedAt  gorm.DeletedAt `gorm:"index"`
	UserId     string         `gorm:"type:varchar(32);not null;index"`
	Name       string         `gorm:"not null"`
	TokenHash  string         `gorm:"type:char(64);not null;uniqueIndex"`
	LastUsedAt *time.Time
	ExpiresAt  time.Time `gorm:"not null"`
}

func Migration20261009100001_create_history() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261009100001_create_history",
		Migrate: func(tx *gorm.DB) error {
			steps := []func() error{
				func() error {
					return tx.AutoMigrate(&Application{}, &ApplicationEvent{}, &NotificationSettings{}, &Notification{}, &ExtensionToken{})
				},
				// never two real (not dry-run) applications for the same job
				func() error {
					return tx.Exec(`CREATE UNIQUE INDEX idx_applications_one_real ON applications (user_id, job_id)
						WHERE NOT is_dry_run AND deleted_at IS NULL`).Error
				},
				func() error { return addUserForeignKey(tx, "applications") },
				func() error { return addUserForeignKey(tx, "application_events") },
				func() error { return addUserForeignKey(tx, "notification_settings") },
				func() error { return addUserForeignKey(tx, "notifications") },
				func() error { return addUserForeignKey(tx, "extension_tokens") },
				func() error {
					return tx.Exec(`ALTER TABLE application_events ADD CONSTRAINT fk_application_events_application
						FOREIGN KEY (application_id) REFERENCES applications(id) ON DELETE CASCADE`).Error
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
			return tx.Migrator().DropTable(&ExtensionToken{}, &Notification{}, &NotificationSettings{}, &ApplicationEvent{}, &Application{})
		},
	}
}
