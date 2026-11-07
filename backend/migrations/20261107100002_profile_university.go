package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// Profiles keep the university apart from the college: Indian forms ask for both (BMSIT, affiliated to VTU).
func Migration20261107100002_profile_university() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261107100002_profile_university",
		Migrate: func(tx *gorm.DB) error {
			return tx.Exec("ALTER TABLE profiles ADD COLUMN IF NOT EXISTS university text").Error
		},
		Rollback: func(tx *gorm.DB) error {
			return tx.Exec("ALTER TABLE profiles DROP COLUMN IF EXISTS university").Error
		},
	}
}
