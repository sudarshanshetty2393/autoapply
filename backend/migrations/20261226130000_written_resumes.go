package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// Migration20261226130000_written_resumes: resumes written in the resume writer, kept as source.
func Migration20261226130000_written_resumes() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261226130000_written_resumes",
		Migrate: func(tx *gorm.DB) error {
			return execAll(tx,
				`CREATE TABLE IF NOT EXISTS written_resumes (
					id varchar(32) PRIMARY KEY,
					user_id varchar(32) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
					name varchar(100) NOT NULL,
					source text NOT NULL,
					template varchar(20) NOT NULL,
					target text NOT NULL DEFAULT '',
					score int,
					revision int NOT NULL DEFAULT 1,
					editor varchar(32) NOT NULL DEFAULT '',
					editor_save int NOT NULL DEFAULT 0,
					resume_id varchar(32) REFERENCES resumes(id) ON DELETE SET NULL,
					print_state varchar(20) NOT NULL DEFAULT 'NONE',
					print_revision int NOT NULL DEFAULT 0,
					print_key text,
					created_at timestamptz NOT NULL,
					updated_at timestamptz NOT NULL
				)`,
				`CREATE INDEX IF NOT EXISTS idx_written_resumes_user ON written_resumes (user_id, updated_at DESC)`,
			)
		},
		Rollback: func(tx *gorm.DB) error {
			return execAll(tx, `DROP TABLE IF EXISTS written_resumes`)
		},
	}
}
