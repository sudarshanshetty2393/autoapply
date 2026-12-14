package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// Migration20261215100000_resume_ats: each resume version keeps its reading into sections (with spelling mistakes)
// and its latest ATS readiness report, as jsonb on the version row; the score has its own column for lists.
// Resumes read before this get theirs from the hourly describe run (it picks versions with no sections).
func Migration20261215100000_resume_ats() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261215100000_resume_ats",
		Migrate: func(tx *gorm.DB) error {
			return execAll(tx,
				`ALTER TABLE resume_versions ADD COLUMN IF NOT EXISTS structured jsonb`,
				`ALTER TABLE resume_versions ADD COLUMN IF NOT EXISTS ats jsonb`,
				`ALTER TABLE resume_versions ADD COLUMN IF NOT EXISTS ats_score smallint`,
				// failed AI readings of the sections; the hourly catch-up stops after RESUME_ATSMAXTRIES
				`ALTER TABLE resume_versions ADD COLUMN IF NOT EXISTS ats_attempts smallint NOT NULL DEFAULT 0`,
				// the ATS keywords of users with few matches: the newest open jobs, walked in order
				`CREATE INDEX IF NOT EXISTS idx_jobs_open_first_seen ON jobs (first_seen_at DESC) WHERE status = 'OPEN' AND deleted_at IS NULL`,
			)
		},
		Rollback: func(tx *gorm.DB) error {
			return execAll(tx,
				`DROP INDEX IF EXISTS idx_jobs_open_first_seen`,
				`ALTER TABLE resume_versions DROP COLUMN IF EXISTS ats_attempts`,
				`ALTER TABLE resume_versions DROP COLUMN IF EXISTS ats_score`,
				`ALTER TABLE resume_versions DROP COLUMN IF EXISTS ats`,
				`ALTER TABLE resume_versions DROP COLUMN IF EXISTS structured`,
			)
		},
	}
}
