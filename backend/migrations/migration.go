package migrations

import (
	"log"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/config"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/storage"
)

func Migrate() {
	c, err := config.NewConfig()
	if err != nil {
		log.Fatalf("Could not load config: %v", err)
	}
	logger.InitLogger()

	db := storage.ConnectPostgresDB(c.DB)

	if err := Run(db); err != nil {
		log.Fatalf("Could not migrate: %v", err)
	}

	logger.GetLogger().Infof("Migration did run successfully")
}

// Run applies every pending migration on db (also used by tests on a fresh database).
func Run(db *gorm.DB) error {
	return gormigrate.New(db, gormigrate.DefaultOptions, getMigrations()).Migrate()
}

func Rollback(args []string) {
	c, err := config.NewConfig()
	if err != nil {
		log.Fatalf("Could not load config: %v", err)
	}
	logger.InitLogger()

	db := storage.ConnectPostgresDB(c.DB)

	m := gormigrate.New(db, gormigrate.DefaultOptions, getMigrations())

	if len(args) > 0 {
		if err := m.RollbackTo(args[0]); err != nil {
			log.Fatalf("Could not rollback to %s: %v", args[0], err)
		}
		logger.GetLogger().Infof("Rolled back to migration %s", args[0])
	} else {
		if err := m.RollbackLast(); err != nil {
			log.Fatalf("Could not rollback last migration: %v", err)
		}
		logger.GetLogger().Infof("Rolled back last migration")
	}
}

// getMigrations lists every migration in the order it runs. Add new ones at the end.
func getMigrations() []*gormigrate.Migration {
	return []*gormigrate.Migration{
		Migration20261002000001_init(),
		Migration20261003100001_create_users(),
		Migration20261003100002_create_invites(),
		Migration20261003100003_create_sessions(),
		Migration20261004100001_create_profiles(),
		Migration20261004100002_create_answers(),
		Migration20261004100003_create_skill_years(),
		Migration20261004100004_create_resumes(),
		Migration20261004100005_river(),
		Migration20261005100001_create_search_profiles(),
		Migration20261006100001_create_companies_jobs(),
		Migration20261007100001_create_matching(),
		Migration20261008100001_create_applying(),
		Migration20261009100001_create_history(),
		Migration20261010100001_drop_run_every_hours(),
		Migration20261011100001_manual_apply_and_apply_mode(),
		Migration20261013100001_widen_job_external_id(),
		Migration20261013100002_drop_search_profile_sources(),
		Migration20261013100003_search_profile_job_categories(),
		Migration20261107100001_reread_jobs_for_new_categories(),
		Migration20261107100002_profile_university(),
		Migration20261107100003_resume_focus(),
		Migration20261206100001_cleanup_indexes(),
		Migration20261206100002_reread_resume_skills(),
		Migration20261211233747_periodic_runs(),
		Migration20261214130000_search_places(),
		Migration20261214140000_resume_years(),
		Migration20261214150000_fit_reviews(),
		Migration20261215100000_resume_ats(),
		Migration20261215120000_feature_usage(),
		Migration20261216100000_tailored_resume(),
		Migration20261226100000_discover_jobs(),
		Migration20261226110000_moved_boards(),
		Migration20261226120000_company_follows(),
		Migration20261226130000_written_resumes(),
		Migration20261226140000_rematch_without_minimum(),
		Migration20261226150000_match_approvals(),
		Migration20261226160000_rematch_unplaced(),
		Migration20261228160000_own_careers_sites(),
		Migration20261228200000_plans(),
		Migration20261229100000_referrals(),
		Migration20261230100000_payments(),
		Migration20261230110000_coupons(),
	}
}
