package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// Migration20261230100000_payments: purchases, the extra credits of packs and when a user was told their plan ends.
func Migration20261230100000_payments() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261230100000_payments",
		Migrate: func(tx *gorm.DB) error {
			return execAll(tx,
				`CREATE TABLE IF NOT EXISTS payments (
					id varchar(32) PRIMARY KEY,
					user_id varchar(32) REFERENCES users(id) ON DELETE SET NULL,
					product varchar(16) NOT NULL,
					kind varchar(16) NOT NULL,
					amount_inr int NOT NULL,
					days int NOT NULL,
					status varchar(16) NOT NULL,
					test boolean NOT NULL,
					provider_id varchar(64),
					method varchar(32),
					problem text,
					plan_ends_at timestamptz,
					paid_at timestamptz,
					refunded_at timestamptz,
					created_at timestamptz NOT NULL,
					updated_at timestamptz NOT NULL
				)`,
				`CREATE INDEX IF NOT EXISTS idx_payments_user ON payments (user_id, created_at DESC)`,
				`CREATE INDEX IF NOT EXISTS idx_payments_open ON payments (created_at) WHERE status IN ('CREATED', 'REFUND_PENDING')`,
				`CREATE TABLE IF NOT EXISTS plan_extras (
					id varchar(32) PRIMARY KEY,
					user_id varchar(32) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
					payment_id varchar(32) NOT NULL REFERENCES payments(id) ON DELETE CASCADE,
					feature varchar(24) NOT NULL,
					amount int NOT NULL,
					created_at timestamptz NOT NULL,
					UNIQUE (payment_id, feature)
				)`,
				`CREATE INDEX IF NOT EXISTS idx_plan_extras_user ON plan_extras (user_id, created_at)`,
				`ALTER TABLE plan_uses ADD COLUMN IF NOT EXISTS extra boolean NOT NULL DEFAULT false`,
				`ALTER TABLE user_plans ADD COLUMN IF NOT EXISTS reminded_at timestamptz`,
			)
		},
		Rollback: func(tx *gorm.DB) error {
			return execAll(tx, `ALTER TABLE user_plans DROP COLUMN IF EXISTS reminded_at`,
				`ALTER TABLE plan_uses DROP COLUMN IF EXISTS extra`, `DROP TABLE IF EXISTS plan_extras`, `DROP TABLE IF EXISTS payments`)
		},
	}
}
