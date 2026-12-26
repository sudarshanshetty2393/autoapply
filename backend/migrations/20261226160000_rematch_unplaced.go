package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// Migration20261226160000_rematch_unplaced: a job the reader couldn't place no longer passes on that alone, so everyone
// waiting on such a match is matched again once.
func Migration20261226160000_rematch_unplaced() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261226160000_rematch_unplaced",
		Migrate: func(tx *gorm.DB) error {
			return execAll(tx,
				`INSERT INTO river_job (kind, args, queue, priority, max_attempts, state)
				SELECT 'rematch_user', jsonb_build_object('userId', u.id), 'user', 1, 3, 'available'
				FROM users u WHERE u.status = 'ACTIVE' AND u.deleted_at IS NULL AND EXISTS (
					SELECT 1 FROM user_job_matches m JOIN jobs j ON j.id = m.job_id JOIN jd_analyses a ON a.jd_hash = j.jd_hash
					WHERE m.user_id = u.id AND m.status = 'REVIEW' AND m.deleted_at IS NULL AND a.role_category = 'OTHER')`,
			)
		},
		Rollback: func(*gorm.DB) error { return nil },
	}
}
