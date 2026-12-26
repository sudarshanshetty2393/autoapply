package migrations

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// Migration20261226110000_moved_boards: two seeded companies moved their job board to Ashby, and three no longer have a
// public one we can read.
func Migration20261226110000_moved_boards() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261226110000_moved_boards",
		Migrate: func(tx *gorm.DB) error {
			return execAll(tx,
				`UPDATE companies SET ats = 'ASHBY', board_token = 'apollo', careers_url = 'https://jobs.ashbyhq.com/apollo',
					crawl_status = 'NEVER' WHERE ats = 'GREENHOUSE' AND board_token = 'apolloio'`,
				`UPDATE companies SET ats = 'ASHBY', board_token = 'thoughtworks', careers_url = 'https://jobs.ashbyhq.com/thoughtworks',
					crawl_status = 'NEVER' WHERE ats = 'GREENHOUSE' AND board_token = 'thoughtworks'`,
				`UPDATE companies SET is_active = false WHERE (ats, board_token) IN
					(('ASHBY', 'cursor'), ('GREENHOUSE', 'coursera'), ('KEKA', 'zenduty'))`,
			)
		},
		Rollback: func(*gorm.DB) error { return nil },
	}
}
