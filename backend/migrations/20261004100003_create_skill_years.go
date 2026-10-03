package migrations

import (
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

type SkillYear struct {
	ID        string         `gorm:"primaryKey;type:varchar(32)"`
	CreatedAt time.Time      `gorm:"not null"`
	UpdatedAt time.Time      `gorm:"not null"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
	UserId    string         `gorm:"type:varchar(32);not null;uniqueIndex:idx_skill_years_user_skill,where:deleted_at IS NULL"`
	Skill     string         `gorm:"type:citext;not null;uniqueIndex:idx_skill_years_user_skill,where:deleted_at IS NULL"`
	Years     float64        `gorm:"type:numeric(4,1);not null;check:chk_skill_years_years,years >= 0"`
}

func Migration20261004100003_create_skill_years() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261004100003_create_skill_years",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&SkillYear{}); err != nil {
				return err
			}
			return addUserForeignKey(tx, "skill_years")
		},
		Rollback: func(tx *gorm.DB) error {
			return tx.Migrator().DropTable(&SkillYear{})
		},
	}
}
