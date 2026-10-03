package migrations

import (
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

type Session struct {
	ID         string         `gorm:"primaryKey;type:varchar(32)"`
	CreatedAt  time.Time      `gorm:"not null"`
	UpdatedAt  time.Time      `gorm:"not null"`
	DeletedAt  gorm.DeletedAt `gorm:"index"`
	UserId     string         `gorm:"type:varchar(32);not null;index"`
	TokenHash  string         `gorm:"type:char(64);not null;uniqueIndex:idx_sessions_token_hash"`
	UserAgent  *string
	IpAddress  *string   `gorm:"type:varchar(64)"`
	ExpiresAt  time.Time `gorm:"not null;index"`
	LastSeenAt time.Time `gorm:"not null"`
	RevokedAt  *time.Time
}

func Migration20261003100003_create_sessions() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261003100003_create_sessions",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&Session{}); err != nil {
				return err
			}

			// a user's sessions are removed with the user
			return tx.Exec(`ALTER TABLE sessions ADD CONSTRAINT fk_sessions_user
				FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE`).Error
		},
		Rollback: func(tx *gorm.DB) error {
			return tx.Migrator().DropTable(&Session{})
		},
	}
}
