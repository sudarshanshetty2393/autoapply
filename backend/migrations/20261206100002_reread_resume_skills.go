package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// The AI now extracts every skill from a resume (it replaces the dictionary's suggestions), so resumes are read
// once more. A role and stack the user corrected stay; only their skills are refreshed. Rollback keeps the data.
func Migration20261206100002_reread_resume_skills() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261206100002_reread_resume_skills",
		Migrate: func(tx *gorm.DB) error {
			return tx.Exec("UPDATE resume_versions SET focus_at = NULL WHERE extraction_status = 'DONE'").Error
		},
		Rollback: func(tx *gorm.DB) error {
			return nil
		},
	}
}
