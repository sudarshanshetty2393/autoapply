package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// Migration20261215120000_feature_usage: how often each user used a metered feature on a day (AI resume rewrites
// now; every plan limit later). One small row per user, feature and day; old days are deleted by cleanup.
func Migration20261215120000_feature_usage() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261215120000_feature_usage",
		Migrate: func(tx *gorm.DB) error {
			return execAll(tx,
				`CREATE TABLE IF NOT EXISTS feature_usage (
					user_id varchar(32) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
					feature varchar(40) NOT NULL,
					day date NOT NULL,
					count integer NOT NULL DEFAULT 0,
					PRIMARY KEY (user_id, feature, day)
				)`,
			)
		},
		Rollback: func(tx *gorm.DB) error {
			return execAll(tx, `DROP TABLE IF EXISTS feature_usage`)
		},
	}
}
