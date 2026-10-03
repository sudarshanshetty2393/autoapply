package migrations

import (
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

type Invite struct {
	ID         string         `gorm:"primaryKey;type:varchar(32)"`
	CreatedAt  time.Time      `gorm:"not null"`
	UpdatedAt  time.Time      `gorm:"not null"`
	DeletedAt  gorm.DeletedAt `gorm:"index"`
	Email      string         `gorm:"type:citext;not null;uniqueIndex:idx_invites_email,where:deleted_at IS NULL"`
	Role       string         `gorm:"type:varchar(16);not null;default:'USER';check:chk_invites_role,role IN ('ADMIN','USER')"`
	Status     string         `gorm:"type:varchar(16);not null;default:'PENDING';index;check:chk_invites_status,status IN ('PENDING','ACCEPTED','REVOKED')"` //nolint:lll // gorm tag
	InvitedBy  *string        `gorm:"type:varchar(32)"`
	AcceptedAt *time.Time
	RevokedAt  *time.Time
	RevokedBy  *string `gorm:"type:varchar(32)"`
}

func Migration20261003100002_create_invites() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261003100002_create_invites",
		Migrate: func(tx *gorm.DB) error {
			return tx.AutoMigrate(&Invite{})
		},
		Rollback: func(tx *gorm.DB) error {
			return tx.Migrator().DropTable(&Invite{})
		},
	}
}
