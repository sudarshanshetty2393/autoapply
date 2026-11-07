package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// Job categories grew from 19 to 43. Saved job readings (a cache keyed by the JD hash) were sorted into the old
// list, so they are cleared and every job is read again the next time it is matched. Rollback keeps the data as is.
func Migration20261107100001_reread_jobs_for_new_categories() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261107100001_reread_jobs_for_new_categories",
		Migrate: func(tx *gorm.DB) error {
			return tx.Exec("DELETE FROM jd_analyses").Error
		},
		Rollback: func(tx *gorm.DB) error {
			return nil
		},
	}
}
