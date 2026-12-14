package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// Migration20261214140000_resume_years: the AI's reading of a resume also gives full-time experience in years and the
// graduation year. Resumes already read are read again (the describe job picks them up), keeping corrections.
func Migration20261214140000_resume_years() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261214140000_resume_years",
		Migrate: func(tx *gorm.DB) error {
			return execAll(tx,
				`ALTER TABLE resume_versions ADD COLUMN IF NOT EXISTS focus_experience_years numeric(4,1)`,
				`ALTER TABLE resume_versions ADD COLUMN IF NOT EXISTS focus_graduation_year integer`,
				`UPDATE resume_versions SET focus_at = NULL WHERE focus_at IS NOT NULL AND extracted_text IS NOT NULL`,
			)
		},
		Rollback: func(tx *gorm.DB) error {
			return execAll(tx,
				`ALTER TABLE resume_versions DROP COLUMN IF EXISTS focus_graduation_year`,
				`ALTER TABLE resume_versions DROP COLUMN IF EXISTS focus_experience_years`,
			)
		},
	}
}
