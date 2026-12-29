package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// Migration20261229100000_referrals: whom a user can ask about a job, and the searches those people came from.
func Migration20261229100000_referrals() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261229100000_referrals",
		Migrate: func(tx *gorm.DB) error {
			return execAll(tx,
				`CREATE TABLE IF NOT EXISTS referral_asks (
					id varchar(32) PRIMARY KEY,
					user_id varchar(32) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
					job_id varchar(32) NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
					message text NOT NULL,
					note text NOT NULL,
					people jsonb NOT NULL,
					rewrites int NOT NULL DEFAULT 0,
					created_at timestamptz NOT NULL,
					updated_at timestamptz NOT NULL,
					UNIQUE (user_id, job_id)
				)`,
				`CREATE INDEX IF NOT EXISTS idx_referral_asks_job ON referral_asks (job_id)`,
				`CREATE TABLE IF NOT EXISTS people_searches (
					company_id varchar(32) NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
					kind varchar(40) NOT NULL,
					people jsonb NOT NULL,
					searched_at timestamptz NOT NULL,
					PRIMARY KEY (company_id, kind)
				)`,
				`CREATE INDEX IF NOT EXISTS idx_people_searches_at ON people_searches (searched_at)`,
			)
		},
		Rollback: func(tx *gorm.DB) error {
			return execAll(tx, `DROP TABLE IF EXISTS people_searches`, `DROP TABLE IF EXISTS referral_asks`)
		},
	}
}
