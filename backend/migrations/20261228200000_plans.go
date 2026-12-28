package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// Migration20261228200000_plans: the plan each user is on and the credits they spent. It replaces the daily counts of
// feature_usage, which nothing reads any more (the table is left for the version before this one).
func Migration20261228200000_plans() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261228200000_plans",
		Migrate: func(tx *gorm.DB) error {
			return execAll(tx,
				`CREATE TABLE IF NOT EXISTS user_plans (
					id varchar(32) PRIMARY KEY,
					user_id varchar(32) NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
					plan varchar(16) NOT NULL,
					starts_at timestamptz NOT NULL,
					ends_at timestamptz NOT NULL,
					given_by varchar(32),
					created_at timestamptz NOT NULL DEFAULT now(),
					updated_at timestamptz NOT NULL DEFAULT now(),
					deleted_at timestamptz
				)`,
				`CREATE TABLE IF NOT EXISTS plan_uses (
					id varchar(32) PRIMARY KEY,
					user_id varchar(32) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
					feature varchar(24) NOT NULL,
					item_id varchar(80) NOT NULL,
					tries int NOT NULL DEFAULT 1,
					created_at timestamptz NOT NULL DEFAULT now(),
					updated_at timestamptz NOT NULL DEFAULT now(),
					deleted_at timestamptz
				)`,
				`CREATE INDEX IF NOT EXISTS idx_plan_uses_item ON plan_uses (user_id, item_id, feature)`,
				`CREATE INDEX IF NOT EXISTS idx_plan_uses_period ON plan_uses (user_id, feature, created_at)`,
			)
		},
		Rollback: func(tx *gorm.DB) error {
			return execAll(tx, `DROP TABLE IF EXISTS plan_uses`, `DROP TABLE IF EXISTS user_plans`)
		},
	}
}
