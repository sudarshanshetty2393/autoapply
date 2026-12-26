package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// Migration20261226140000_rematch_without_minimum: the lowest score no longer hides jobs from Matches, so everyone with
// a search is matched again once, over the open jobs already read.
func Migration20261226140000_rematch_without_minimum() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261226140000_rematch_without_minimum",
		Migrate: func(tx *gorm.DB) error {
			return execAll(tx,
				`INSERT INTO river_job (kind, args, queue, priority, max_attempts, state)
				SELECT 'rematch_user', jsonb_build_object('userId', u.id), 'user', 1, 3, 'available'
				FROM users u WHERE u.status = 'ACTIVE' AND u.deleted_at IS NULL
					AND EXISTS (SELECT 1 FROM search_profiles p WHERE p.user_id = u.id AND p.is_enabled AND p.deleted_at IS NULL)`,
			)
		},
		Rollback: func(*gorm.DB) error { return nil },
	}
}
