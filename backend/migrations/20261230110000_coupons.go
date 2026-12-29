package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// Migration20261230110000_coupons: coupons, and on each payment the one used and the price before it.
func Migration20261230110000_coupons() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261230110000_coupons",
		Migrate: func(tx *gorm.DB) error {
			return execAll(tx,
				`CREATE TABLE IF NOT EXISTS coupons (
					id varchar(32) PRIMARY KEY,
					code varchar(20) NOT NULL UNIQUE,
					percent_off int NOT NULL CHECK (percent_off BETWEEN 1 AND 99),
					max_uses int NOT NULL CHECK (max_uses > 0),
					active boolean NOT NULL,
					created_by varchar(32) NOT NULL,
					created_at timestamptz NOT NULL,
					updated_at timestamptz NOT NULL
				)`,
				`ALTER TABLE payments ADD COLUMN IF NOT EXISTS coupon_id varchar(32) REFERENCES coupons(id)`,
				`ALTER TABLE payments ADD COLUMN IF NOT EXISTS coupon_code varchar(20) NOT NULL DEFAULT ''`,
				`ALTER TABLE payments ADD COLUMN IF NOT EXISTS full_inr int NOT NULL DEFAULT 0`,
				`UPDATE payments SET full_inr = amount_inr WHERE full_inr = 0`,
				`CREATE INDEX IF NOT EXISTS idx_payments_coupon ON payments (coupon_id) WHERE coupon_id IS NOT NULL`,
			)
		},
		Rollback: func(tx *gorm.DB) error {
			return execAll(tx, `ALTER TABLE payments DROP COLUMN IF EXISTS full_inr`, `ALTER TABLE payments DROP COLUMN IF EXISTS coupon_code`,
				`ALTER TABLE payments DROP COLUMN IF EXISTS coupon_id`, `DROP TABLE IF EXISTS coupons`)
		},
	}
}
