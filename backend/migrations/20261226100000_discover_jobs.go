package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// Migration20261226100000_discover_jobs: what a posting says (kinds of work, level, cities, years, skills) is read once
// and kept on the job, so Find jobs can filter and score every open job without AI. Jobs already stored are read by the
// worker (read_job_facts). A user can save jobs, and put any job into their matches themselves (picked).
func Migration20261226100000_discover_jobs() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261226100000_discover_jobs",
		Migrate: func(tx *gorm.DB) error {
			return execAll(tx,
				`ALTER TABLE jobs
					ADD COLUMN IF NOT EXISTS kinds text[] NOT NULL DEFAULT '{}',
					ADD COLUMN IF NOT EXISTS software boolean NOT NULL DEFAULT false,
					ADD COLUMN IF NOT EXISTS level varchar(10) NOT NULL DEFAULT '',
					ADD COLUMN IF NOT EXISTS in_india boolean NOT NULL DEFAULT false,
					ADD COLUMN IF NOT EXISTS cities text[] NOT NULL DEFAULT '{}',
					ADD COLUMN IF NOT EXISTS exp_min smallint,
					ADD COLUMN IF NOT EXISTS exp_max smallint,
					ADD COLUMN IF NOT EXISTS skills text[] NOT NULL DEFAULT '{}',
					ADD COLUMN IF NOT EXISTS facts_read boolean NOT NULL DEFAULT false`,
				`CREATE INDEX IF NOT EXISTS idx_jobs_open_india ON jobs (COALESCE(posted_at, first_seen_at) DESC)
					WHERE status = 'OPEN' AND in_india AND deleted_at IS NULL`,
				`CREATE INDEX IF NOT EXISTS idx_jobs_no_facts ON jobs (id) WHERE status = 'OPEN' AND NOT facts_read`,
				`CREATE TABLE IF NOT EXISTS saved_jobs (
					user_id varchar(32) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
					job_id varchar(32) NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
					created_at timestamptz NOT NULL,
					PRIMARY KEY (user_id, job_id)
				)`,
				`ALTER TABLE user_job_matches ADD COLUMN IF NOT EXISTS picked boolean NOT NULL DEFAULT false`,
			)
		},
		Rollback: func(tx *gorm.DB) error {
			return execAll(tx,
				`ALTER TABLE user_job_matches DROP COLUMN IF EXISTS picked`,
				`DROP TABLE IF EXISTS saved_jobs`,
				`DROP INDEX IF EXISTS idx_jobs_no_facts`,
				`DROP INDEX IF EXISTS idx_jobs_open_india`,
				`ALTER TABLE jobs DROP COLUMN IF EXISTS kinds, DROP COLUMN IF EXISTS software, DROP COLUMN IF EXISTS level,
					DROP COLUMN IF EXISTS in_india, DROP COLUMN IF EXISTS cities, DROP COLUMN IF EXISTS exp_min,
					DROP COLUMN IF EXISTS exp_max, DROP COLUMN IF EXISTS skills, DROP COLUMN IF EXISTS facts_read`,
			)
		},
	}
}
