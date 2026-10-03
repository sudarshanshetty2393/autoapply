package migrations

import (
	"context"

	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/riverqueue/river/riverdriver/riverdatabasesql"
	"github.com/riverqueue/river/rivermigrate"
	"gorm.io/gorm"
)

// Migration20261004100005_river creates River's job queue tables (river_job, river_queue, ...).
func Migration20261004100005_river() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261004100005_river",
		Migrate: func(tx *gorm.DB) error {
			return runRiverMigration(tx, rivermigrate.DirectionUp, nil)
		},
		Rollback: func(tx *gorm.DB) error {
			return runRiverMigration(tx, rivermigrate.DirectionDown, &rivermigrate.MigrateOpts{TargetVersion: -1})
		},
	}
}

func runRiverMigration(tx *gorm.DB, direction rivermigrate.Direction, opts *rivermigrate.MigrateOpts) error {
	sqlDB, err := tx.DB()
	if err != nil {
		return err
	}

	migrator, err := rivermigrate.New(riverdatabasesql.New(sqlDB), nil)
	if err != nil {
		return err
	}

	_, err = migrator.Migrate(context.Background(), direction, opts)

	return err
}
