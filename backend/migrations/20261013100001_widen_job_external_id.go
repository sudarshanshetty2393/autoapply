package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// Workday identifies a job by its page path ("/job/Bengaluru-India/Long-Title_JR123"), which can be longer
// than 120 characters.
func Migration20261013100001_widen_job_external_id() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261013100001_widen_job_external_id",
		Migrate: func(tx *gorm.DB) error {
			return tx.Exec("ALTER TABLE jobs ALTER COLUMN external_id TYPE varchar(512)").Error
		},
		Rollback: func(tx *gorm.DB) error {
			// fails while a stored id is longer than 120 characters, leaving the column as it is
			return tx.Exec("ALTER TABLE jobs ALTER COLUMN external_id TYPE varchar(120)").Error
		},
	}
}
