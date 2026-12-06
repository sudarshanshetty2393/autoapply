package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// Indexes for the daily cleanup of closed jobs: finding old closed jobs, checking nothing points to them, and
// the cascade to skip records, which grow with every user.
func Migration20261206100001_cleanup_indexes() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261206100001_cleanup_indexes",
		Migrate: func(tx *gorm.DB) error {
			return execAll(tx,
				`CREATE INDEX IF NOT EXISTS idx_jobs_closed_at ON jobs (closed_at) WHERE status = 'CLOSED'`,
				`CREATE INDEX IF NOT EXISTS idx_skipped_jobs_job_id ON skipped_jobs (job_id)`,
				`CREATE INDEX IF NOT EXISTS idx_applications_job_id ON applications (job_id)`,
				`CREATE INDEX IF NOT EXISTS idx_apply_attempts_job_id ON apply_attempts (job_id)`,
			)
		},
		Rollback: func(tx *gorm.DB) error {
			return execAll(tx,
				`DROP INDEX IF EXISTS idx_apply_attempts_job_id`,
				`DROP INDEX IF EXISTS idx_applications_job_id`,
				`DROP INDEX IF EXISTS idx_skipped_jobs_job_id`,
				`DROP INDEX IF EXISTS idx_jobs_closed_at`,
			)
		},
	}
}
