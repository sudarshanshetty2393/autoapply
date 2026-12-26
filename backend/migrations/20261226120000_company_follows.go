package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// Migration20261226120000_company_follows: the companies a user follows; new jobs there that fit them are sent as one
// alert (on_followed), looking at what came in since followed_checked_at.
func Migration20261226120000_company_follows() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261226120000_company_follows",
		Migrate: func(tx *gorm.DB) error {
			return execAll(tx,
				`CREATE TABLE IF NOT EXISTS company_follows (
					user_id varchar(32) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
					company_id varchar(32) NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
					created_at timestamptz NOT NULL,
					PRIMARY KEY (user_id, company_id)
				)`,
				`ALTER TABLE notification_settings
					ADD COLUMN IF NOT EXISTS on_followed boolean NOT NULL DEFAULT true,
					ADD COLUMN IF NOT EXISTS followed_checked_at timestamptz`,
			)
		},
		Rollback: func(tx *gorm.DB) error {
			return execAll(tx,
				`ALTER TABLE notification_settings DROP COLUMN IF EXISTS on_followed, DROP COLUMN IF EXISTS followed_checked_at`,
				`DROP TABLE IF EXISTS company_follows`,
			)
		},
	}
}
