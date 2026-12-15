package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// Migration20261216100000_tailored_resume: a match can carry a resume tailored for its job (reviewed and approved by
// the user), and an application records whether it sent one. Nullable columns: nothing is stored for other matches.
func Migration20261216100000_tailored_resume() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261216100000_tailored_resume",
		Migrate: func(tx *gorm.DB) error {
			return execAll(tx,
				`ALTER TABLE user_job_matches ADD COLUMN IF NOT EXISTS tailored jsonb`,
				`ALTER TABLE user_job_matches ADD COLUMN IF NOT EXISTS tailored_key text`,
				`ALTER TABLE user_job_matches ADD COLUMN IF NOT EXISTS tailored_state varchar(12)`,
				`ALTER TABLE applications ADD COLUMN IF NOT EXISTS tailored boolean NOT NULL DEFAULT false`,
			)
		},
		Rollback: func(tx *gorm.DB) error {
			return execAll(tx,
				`ALTER TABLE applications DROP COLUMN IF EXISTS tailored`,
				`ALTER TABLE user_job_matches DROP COLUMN IF EXISTS tailored_state`,
				`ALTER TABLE user_job_matches DROP COLUMN IF EXISTS tailored_key`,
				`ALTER TABLE user_job_matches DROP COLUMN IF EXISTS tailored`,
			)
		},
	}
}
