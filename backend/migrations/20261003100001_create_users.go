package migrations

import (
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

type User struct {
	ID          string         `gorm:"primaryKey;type:varchar(32)"`
	CreatedAt   time.Time      `gorm:"not null"`
	UpdatedAt   time.Time      `gorm:"not null"`
	DeletedAt   gorm.DeletedAt `gorm:"index"`
	Email       string         `gorm:"type:citext;not null;uniqueIndex:idx_users_email,where:deleted_at IS NULL"`
	Name        *string
	AvatarURL   *string
	GoogleSub   *string `gorm:"uniqueIndex:idx_users_google_sub,where:deleted_at IS NULL"`
	Role        string  `gorm:"type:varchar(16);not null;default:'USER';check:chk_users_role,role IN ('ADMIN','USER')"`
	Status      string  `gorm:"type:varchar(16);not null;default:'ACTIVE';check:chk_users_status,status IN ('ACTIVE','DISABLED')"`
	LastLoginAt *time.Time
}

func Migration20261003100001_create_users() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261003100001_create_users",
		Migrate: func(tx *gorm.DB) error {
			return tx.AutoMigrate(&User{})
		},
		Rollback: func(tx *gorm.DB) error {
			return tx.Migrator().DropTable(&User{})
		},
	}
}
