package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// Each search now names the job categories it wants. Searches made before were all for engineering jobs.
func Migration20261013100003_search_profile_job_categories() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261013100003_search_profile_job_categories",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec(`ALTER TABLE search_profiles ADD COLUMN IF NOT EXISTS job_categories text[]
				DEFAULT '{BACKEND,FRONTEND,FULL_STACK,MOBILE,DATA,DEVOPS,ML,QA}'`).Error; err != nil {
				return err
			}

			return tx.Exec("ALTER TABLE search_profiles ALTER COLUMN job_categories DROP DEFAULT").Error
		},
		Rollback: func(tx *gorm.DB) error {
			return tx.Exec("ALTER TABLE search_profiles DROP COLUMN IF EXISTS job_categories").Error
		},
	}
}
