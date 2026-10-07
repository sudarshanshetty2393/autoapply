package migrations

import (
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

type UserCompanyPref struct {
	ID        string         `gorm:"primaryKey;type:varchar(32)"`
	CreatedAt time.Time      `gorm:"not null"`
	UpdatedAt time.Time      `gorm:"not null"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
	UserId    string         `gorm:"type:varchar(32);not null;uniqueIndex:idx_user_company_pref,where:deleted_at IS NULL"`
	CompanyId string         `gorm:"type:varchar(32);not null;uniqueIndex:idx_user_company_pref,where:deleted_at IS NULL"`
	ApplyMode string         `gorm:"type:varchar(8);not null"`
}

// renames from the Continue-later queue to the Manual apply list, applied in order and undone in reverse order:
// each undo runs while the table still has its new name, except the last one, which renames the table back
var manualRenames = [][2]string{
	{"ALTER TABLE continue_queue RENAME TO manual_apply_items", "ALTER TABLE manual_apply_items RENAME TO continue_queue"},
	{
		"ALTER TABLE manual_apply_items RENAME CONSTRAINT continue_queue_pkey TO manual_apply_items_pkey",
		"ALTER TABLE manual_apply_items RENAME CONSTRAINT manual_apply_items_pkey TO continue_queue_pkey",
	},
	{
		"ALTER TABLE manual_apply_items RENAME CONSTRAINT fk_continue_queue_match TO fk_manual_apply_items_match",
		"ALTER TABLE manual_apply_items RENAME CONSTRAINT fk_manual_apply_items_match TO fk_continue_queue_match",
	},
	{
		"ALTER TABLE manual_apply_items RENAME CONSTRAINT fk_continue_queue_user TO fk_manual_apply_items_user",
		"ALTER TABLE manual_apply_items RENAME CONSTRAINT fk_manual_apply_items_user TO fk_continue_queue_user",
	},
	{
		"ALTER INDEX idx_continue_queue_job_id RENAME TO idx_manual_apply_items_job_id",
		"ALTER INDEX idx_manual_apply_items_job_id RENAME TO idx_continue_queue_job_id",
	},
	{
		"ALTER INDEX idx_continue_queue_match_id RENAME TO idx_manual_apply_items_match_id",
		"ALTER INDEX idx_manual_apply_items_match_id RENAME TO idx_continue_queue_match_id",
	},
	{
		"ALTER INDEX idx_continue_queue_deleted_at RENAME TO idx_manual_apply_items_deleted_at",
		"ALTER INDEX idx_manual_apply_items_deleted_at RENAME TO idx_continue_queue_deleted_at",
	},
	{
		"ALTER INDEX idx_continue_user_status RENAME TO idx_manual_user_status",
		"ALTER INDEX idx_manual_user_status RENAME TO idx_continue_user_status",
	},
}

// Companies get an apply mode (AUTO, or MANUAL when the bot can't fill their forms), users can override it,
// and the Continue-later queue becomes the Manual apply list: one item per user and job, with a JD snapshot
// and the match's score so it can be sorted, plus snooze and archive.
func Migration20261011100001_manual_apply_and_apply_mode() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "20261011100001_manual_apply_and_apply_mode",
		Migrate: func(db *gorm.DB) error {
			return db.Transaction(migrateManualApply)
		},
		Rollback: func(db *gorm.DB) error {
			return db.Transaction(rollbackManualApply)
		},
	}
}

// migrateManualApply runs in one transaction: a failure leaves nothing half done.
func migrateManualApply(tx *gorm.DB) error {
	steps := []string{
		`ALTER TABLE companies
					ADD COLUMN apply_mode varchar(8) NOT NULL DEFAULT 'AUTO',
					ADD COLUMN apply_mode_reason varchar(24),
					ADD COLUMN detect_status varchar(8) NOT NULL DEFAULT 'DONE',
					ADD COLUMN consecutive_blocks bigint NOT NULL DEFAULT 0`,
		// the form handlers that exist today; the worker's apply-mode recheck keeps this current afterwards
		`UPDATE companies SET apply_mode = 'MANUAL', apply_mode_reason = 'NO_HANDLER'
					WHERE ats NOT IN ('GREENHOUSE', 'LEVER')`,
	}
	for _, r := range manualRenames {
		steps = append(steps, r[0])
	}
	steps = append(steps,
		`DROP INDEX idx_continue_one_open`,
		`ALTER TABLE manual_apply_items
					ADD COLUMN jd_snapshot text NOT NULL DEFAULT '',
					ADD COLUMN match_score numeric,
					ADD COLUMN match_reason text,
					ADD COLUMN tier bigint NOT NULL DEFAULT 4,
					ADD COLUMN job_posted_at timestamptz,
					ADD COLUMN snooze_until timestamptz`,
		`UPDATE manual_apply_items i SET jd_snapshot = COALESCE(j.jd_text, ''), job_posted_at = j.posted_at
					FROM jobs j WHERE j.id = i.job_id`,
		`UPDATE manual_apply_items i SET match_score = m.score, match_reason = m.reason, tier = m.tier
					FROM user_job_matches m WHERE m.id = i.match_id`,
		`UPDATE manual_apply_items SET status = CASE status
					WHEN 'OPEN' THEN 'PENDING' WHEN 'DONE' THEN 'APPLIED' WHEN 'DISMISSED' THEN 'SKIPPED' ELSE status END`,
		`UPDATE manual_apply_items SET reason = 'NO_HANDLER' WHERE reason = 'UNSUPPORTED'`,
		// one item per user and job: keep the newest of any duplicates
		`UPDATE manual_apply_items SET deleted_at = now() WHERE id IN (
					SELECT id FROM (SELECT id, row_number() OVER (PARTITION BY user_id, job_id ORDER BY created_at DESC) AS n
						FROM manual_apply_items WHERE deleted_at IS NULL) d WHERE d.n > 1)`,
		`CREATE UNIQUE INDEX idx_manual_one_per_job ON manual_apply_items (user_id, job_id) WHERE deleted_at IS NULL`,
	)

	for _, sql := range steps {
		if err := tx.Exec(sql).Error; err != nil {
			return err
		}
	}

	if err := tx.AutoMigrate(&UserCompanyPref{}); err != nil {
		return err
	}
	if err := addUserForeignKey(tx, "user_company_prefs"); err != nil {
		return err
	}

	return tx.Exec(`ALTER TABLE user_company_prefs ADD CONSTRAINT fk_user_company_prefs_company
				FOREIGN KEY (company_id) REFERENCES companies(id) ON DELETE CASCADE`).Error
}

func rollbackManualApply(tx *gorm.DB) error {
	if err := tx.Migrator().DropTable(&UserCompanyPref{}); err != nil {
		return err
	}

	steps := []string{
		`DROP INDEX IF EXISTS idx_manual_one_per_job`,
		`UPDATE manual_apply_items SET status = CASE status
					WHEN 'PENDING' THEN 'OPEN' WHEN 'SNOOZED' THEN 'OPEN' WHEN 'APPLIED' THEN 'DONE'
					WHEN 'SKIPPED' THEN 'DISMISSED' WHEN 'ARCHIVED' THEN 'EXPIRED' ELSE status END`,
		`UPDATE manual_apply_items SET reason = 'UNSUPPORTED' WHERE reason IN ('NO_HANDLER', 'MANUAL_COMPANY')`,
		`ALTER TABLE manual_apply_items DROP COLUMN jd_snapshot, DROP COLUMN match_score, DROP COLUMN match_reason,
					DROP COLUMN tier, DROP COLUMN job_posted_at, DROP COLUMN snooze_until`,
		// only one open item per job existed before
		`UPDATE manual_apply_items SET deleted_at = now() WHERE id IN (
					SELECT id FROM (SELECT id, row_number() OVER (PARTITION BY user_id, job_id ORDER BY created_at DESC) AS n
						FROM manual_apply_items WHERE deleted_at IS NULL AND status = 'OPEN') d WHERE d.n > 1)`,
		`CREATE UNIQUE INDEX idx_continue_one_open ON manual_apply_items (user_id, job_id)
					WHERE status = 'OPEN' AND deleted_at IS NULL`,
	}
	for i := len(manualRenames) - 1; i >= 0; i-- {
		steps = append(steps, manualRenames[i][1])
	}
	steps = append(steps, `ALTER TABLE companies DROP COLUMN apply_mode, DROP COLUMN apply_mode_reason,
				DROP COLUMN detect_status, DROP COLUMN consecutive_blocks`)

	for _, sql := range steps {
		if err := tx.Exec(sql).Error; err != nil {
			return err
		}
	}

	return nil
}
