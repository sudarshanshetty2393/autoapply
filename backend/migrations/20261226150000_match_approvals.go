package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// Migration20261226150000_match_approvals records who queued a match. Matches past review were the user's own decision
// when their search asks first or they approved a tailored resume.
func Migration20261226150000_match_approvals() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261226150000_match_approvals",
		Migrate: func(tx *gorm.DB) error {
			return execAll(tx,
				`ALTER TABLE user_job_matches ADD COLUMN IF NOT EXISTS approved_by_user boolean NOT NULL DEFAULT false`,
				`UPDATE user_job_matches m SET approved_by_user = true
				WHERE m.status NOT IN ('REVIEW', 'REJECTED', 'EXPIRED') AND (m.tailored_state IS NOT NULL OR EXISTS (
					SELECT 1 FROM search_profiles p WHERE p.id = m.search_profile_id AND p.apply_mode = 'REVIEW_FIRST'))`,
			)
		},
		Rollback: func(tx *gorm.DB) error {
			return execAll(tx, `ALTER TABLE user_job_matches DROP COLUMN IF EXISTS approved_by_user`)
		},
	}
}
