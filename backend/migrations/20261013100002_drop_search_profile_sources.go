package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// The search profile's job-board list was never used by matching; jobs from every board are matched.
func Migration20261013100002_drop_search_profile_sources() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261013100002_drop_search_profile_sources",
		Migrate: func(tx *gorm.DB) error {
			return tx.Exec("ALTER TABLE search_profiles DROP COLUMN IF EXISTS sources").Error
		},
		Rollback: func(tx *gorm.DB) error {
			return tx.Exec("ALTER TABLE search_profiles ADD COLUMN IF NOT EXISTS sources text[] DEFAULT '{GREENHOUSE,LEVER,ASHBY}'").Error
		},
	}
}
