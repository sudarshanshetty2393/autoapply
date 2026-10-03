package migrations

import (
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/lib/pq"
	"gorm.io/gorm"
)

type Answer struct {
	ID        string         `gorm:"primaryKey;type:varchar(32)"`
	CreatedAt time.Time      `gorm:"not null"`
	UpdatedAt time.Time      `gorm:"not null"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
	UserId    string         `gorm:"type:varchar(32);not null;uniqueIndex:idx_answers_user_key,where:deleted_at IS NULL"`
	Key       string         `gorm:"type:varchar(50);not null;uniqueIndex:idx_answers_user_key,where:deleted_at IS NULL"`
	Question  string         `gorm:"not null;default:''"`
	Type      string         `gorm:"type:varchar(16);not null;check:chk_answers_type,type IN ('TEXT','YES_NO','CHOICE')"`
	Options   pq.StringArray `gorm:"type:text[]"`
	Value     string         `gorm:"not null;default:''"`
	Variants  string         `gorm:"type:jsonb;not null;default:'{}'"`
}

func Migration20261004100002_create_answers() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261004100002_create_answers",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&Answer{}); err != nil {
				return err
			}
			return addUserForeignKey(tx, "answers")
		},
		Rollback: func(tx *gorm.DB) error {
			return tx.Migrator().DropTable(&Answer{})
		},
	}
}
