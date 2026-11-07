package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// Each resume version gets the AI's reading of the whole resume (the role it targets, its main stack), and each
// match records who picked its resume and why.
func Migration20261107100003_resume_focus() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261107100003_resume_focus",
		Migrate: func(tx *gorm.DB) error {
			return execAll(tx,
				`ALTER TABLE resume_versions ADD COLUMN IF NOT EXISTS focus_role text,
					ADD COLUMN IF NOT EXISTS focus_stack text[],
					ADD COLUMN IF NOT EXISTS focus_domains text[],
					ADD COLUMN IF NOT EXISTS focus_summary text,
					ADD COLUMN IF NOT EXISTS focus_at timestamptz,
					ADD COLUMN IF NOT EXISTS focus_edited boolean NOT NULL DEFAULT false`,
				`ALTER TABLE user_job_matches ADD COLUMN IF NOT EXISTS resume_pick text NOT NULL DEFAULT 'SCORE',
					ADD COLUMN IF NOT EXISTS resume_reason text`,
			)
		},
		Rollback: func(tx *gorm.DB) error {
			return execAll(tx,
				`ALTER TABLE user_job_matches DROP COLUMN IF EXISTS resume_reason, DROP COLUMN IF EXISTS resume_pick`,
				`ALTER TABLE resume_versions DROP COLUMN IF EXISTS focus_edited, DROP COLUMN IF EXISTS focus_at,
					DROP COLUMN IF EXISTS focus_summary, DROP COLUMN IF EXISTS focus_domains,
					DROP COLUMN IF EXISTS focus_stack, DROP COLUMN IF EXISTS focus_role`,
			)
		},
	}
}
