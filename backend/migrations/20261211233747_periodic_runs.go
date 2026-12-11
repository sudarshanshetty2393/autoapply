package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// Migration20261211233747_periodic_runs is the "database diet": when each scheduled job last ran (the worker works
// in bursts, so it decides what's due itself), daily counts of jobs skipped for their title (instead of a row per
// user per job), a flag for job texts already stripped of filler, and lz4 compression for job texts.
func Migration20261211233747_periodic_runs() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261211233747_periodic_runs",
		Migrate: func(tx *gorm.DB) error {
			return execAll(tx,
				`CREATE TABLE IF NOT EXISTS periodic_runs (
					kind varchar(64) PRIMARY KEY,
					last_run_at timestamptz NOT NULL
				)`,
				`CREATE TABLE IF NOT EXISTS skip_counts (
					user_id varchar(32) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
					search_profile_id varchar(32) NOT NULL,
					day date NOT NULL,
					reason text NOT NULL,
					jobs integer NOT NULL DEFAULT 0,
					PRIMARY KEY (user_id, search_profile_id, day, reason)
				)`,
				`ALTER TABLE jobs ADD COLUMN IF NOT EXISTS jd_trimmed boolean NOT NULL DEFAULT false`,
				`CREATE INDEX IF NOT EXISTS idx_jobs_jd_untrimmed ON jobs (id) WHERE NOT jd_trimmed`,
				`CREATE INDEX IF NOT EXISTS idx_skipped_jobs_updated_at ON skipped_jobs (updated_at)`,
				// lz4 needs a server built with it (Neon and the official images are); without it texts stay pglz
				`DO $$ BEGIN
					ALTER TABLE jobs ALTER COLUMN jd_text SET COMPRESSION lz4;
				EXCEPTION WHEN OTHERS THEN
					RAISE NOTICE 'lz4 compression is not available: %', SQLERRM;
				END $$`,
			)
		},
		Rollback: func(tx *gorm.DB) error {
			return execAll(tx,
				`DO $$ BEGIN
					ALTER TABLE jobs ALTER COLUMN jd_text SET COMPRESSION pglz;
				EXCEPTION WHEN OTHERS THEN NULL;
				END $$`,
				`DROP INDEX IF EXISTS idx_skipped_jobs_updated_at`,
				`DROP INDEX IF EXISTS idx_jobs_jd_untrimmed`,
				`ALTER TABLE jobs DROP COLUMN IF EXISTS jd_trimmed`,
				`DROP TABLE IF EXISTS skip_counts`,
				`DROP TABLE IF EXISTS periodic_runs`,
			)
		},
	}
}
