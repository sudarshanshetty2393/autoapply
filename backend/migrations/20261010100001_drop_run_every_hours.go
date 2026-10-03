package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// The per-user "run every N hours" setting was never used: applying runs continuously
// within active hours, paced by gaps and limits.
func Migration20261010100001_drop_run_every_hours() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261010100001_drop_run_every_hours",
		Migrate: func(tx *gorm.DB) error {
			return tx.Exec("ALTER TABLE user_controls DROP COLUMN IF EXISTS run_every_hours").Error
		},
		Rollback: func(tx *gorm.DB) error {
			return tx.Exec("ALTER TABLE user_controls ADD COLUMN IF NOT EXISTS run_every_hours bigint NOT NULL DEFAULT 6").Error
		},
	}
}
