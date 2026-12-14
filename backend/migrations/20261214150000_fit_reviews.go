package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// Migration20261214150000_fit_reviews: the AI's direct reading of a resume against a job (one per user, job and
// resume version), kept so a re-match reuses it instead of asking again; counted per month for the review limit.
func Migration20261214150000_fit_reviews() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261214150000_fit_reviews",
		Migrate: func(tx *gorm.DB) error {
			return execAll(tx,
				`CREATE TABLE IF NOT EXISTS fit_reviews (
					id varchar(32) PRIMARY KEY,
					created_at timestamptz NOT NULL DEFAULT now(),
					updated_at timestamptz NOT NULL DEFAULT now(),
					deleted_at timestamptz,
					user_id varchar(32) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
					job_id varchar(32) NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
					resume_version_id varchar(32) NOT NULL REFERENCES resume_versions(id) ON DELETE CASCADE,
					score integer NOT NULL,
					verdict varchar(16) NOT NULL,
					reasons text[] NOT NULL DEFAULT '{}',
					gaps text[] NOT NULL DEFAULT '{}',
					provider varchar(32) NOT NULL DEFAULT ''
				)`,
				`CREATE UNIQUE INDEX IF NOT EXISTS idx_fit_reviews_user_job_version ON fit_reviews (user_id, job_id, resume_version_id)`,
				`CREATE INDEX IF NOT EXISTS idx_fit_reviews_user_created ON fit_reviews (user_id, created_at)`,
				`CREATE INDEX IF NOT EXISTS idx_fit_reviews_job ON fit_reviews (job_id)`,
			)
		},
		Rollback: func(tx *gorm.DB) error {
			return execAll(tx, `DROP TABLE IF EXISTS fit_reviews`)
		},
	}
}
