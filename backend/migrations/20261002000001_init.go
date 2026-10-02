package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func Migration20261002000001_init() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261002000001_init",
		Migrate: func(tx *gorm.DB) error {
			// citext gives case-insensitive text columns (emails, company names)
			return tx.Exec("CREATE EXTENSION IF NOT EXISTS citext").Error
		},
		Rollback: func(tx *gorm.DB) error {
			return tx.Exec("DROP EXTENSION IF EXISTS citext").Error
		},
	}
}
