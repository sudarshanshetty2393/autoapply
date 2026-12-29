package repository

import (
	"context"
	"database/sql"
	"strings"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
)

// OwnedTable is a table with a user's rows, and the columns a copy of them leaves out: secrets and inner workings.
type OwnedTable struct {
	Name string
	Omit []string
}

// OwnedTables is what a user's copy of their data holds.
var OwnedTables = []OwnedTable{
	{Name: "profiles"},
	{Name: "answers"},
	{Name: "skill_years"},
	{Name: "search_profiles"},
	{Name: "resumes"},
	{Name: "resume_versions", Omit: []string{"embedding", "storage_key"}},
	{Name: "written_resumes", Omit: []string{"print_key", "editor", "editor_save"}},
	{Name: "saved_jobs"},
	{Name: "company_follows"},
	{Name: "user_company_prefs"},
	{Name: "salary_bands"},
	{Name: "user_job_matches", Omit: []string{"tailored_key", "dedup_hash"}},
	{Name: "fit_reviews"},
	{Name: "referral_asks"},
	{Name: "manual_apply_items", Omit: []string{"screenshot_key"}},
	{Name: "unanswered_questions"},
	{Name: "applications", Omit: []string{"screenshot_before_key", "screenshot_after_key"}},
	{Name: "application_events"},
	{Name: "apply_attempts", Omit: []string{"screenshot_key"}},
	{Name: "user_controls"},
	{Name: "notification_settings", Omit: []string{"link_code_hash"}},
	{Name: "notifications"},
	{Name: "user_plans"},
	{Name: "plan_uses"},
	{Name: "plan_extras"},
	{Name: "payments"},
	{Name: "sessions", Omit: []string{"token_hash"}},
	{Name: "extension_tokens", Omit: []string{"token_hash"}},
}

// NotCopied are tables with a user's id that say nothing about them: why jobs were passed over, and counters.
var NotCopied = []string{"skipped_jobs", "skip_counts", "feature_usage"}

// OwnedFile is a stored file of a user.
type OwnedFile struct {
	Key  string
	Name string // for the user's copy; "" for screenshots
}

type AccountRepository interface {
	// Rows calls each with every row of a user in a table, as JSON
	Rows(ctx context.Context, t OwnedTable, userId string, each func(row []byte) error) error
	Files(ctx context.Context, userId string, db *gorm.DB) ([]OwnedFile, httperror.AppError)
	// Delete removes the user and everything that is theirs. Payments stay, without the user
	Delete(ctx context.Context, user entity.User, tx *gorm.DB) httperror.AppError
}

type accountRepository struct {
	DB *gorm.DB
}

func NewAccountRepository(db *gorm.DB) AccountRepository {
	return &accountRepository{DB: db}
}

func (u accountRepository) Rows(ctx context.Context, t OwnedTable, userId string, each func(row []byte) error) error {
	query := "SELECT (to_jsonb(t) - string_to_array(@omit, ',') - 'deleted_at')::text FROM " + t.Name + " t WHERE user_id = @user"
	rows, err := u.DB.WithContext(ctx).Raw(query, sql.Named("omit", strings.Join(t.Omit, ",")), sql.Named("user", userId)).Rows()
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var row []byte
		if err := rows.Scan(&row); err != nil {
			return err
		}
		if err := each(row); err != nil {
			return err
		}
	}

	return rows.Err()
}

func (u accountRepository) Files(ctx context.Context, userId string, db *gorm.DB) ([]OwnedFile, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}
	var out []OwnedFile
	err := tx.WithContext(ctx).Raw(`
		SELECT key, max(name) AS name FROM (
			SELECT storage_key AS key, file_name AS name FROM resume_versions WHERE user_id = @user
			UNION ALL SELECT print_key, name || '.pdf' FROM written_resumes WHERE user_id = @user
			UNION ALL SELECT tailored_key, 'tailored-' || id || '.pdf' FROM user_job_matches WHERE user_id = @user
			UNION ALL SELECT screenshot_before_key, '' FROM applications WHERE user_id = @user
			UNION ALL SELECT screenshot_after_key, '' FROM applications WHERE user_id = @user
			UNION ALL SELECT screenshot_key, '' FROM apply_attempts WHERE user_id = @user
			UNION ALL SELECT screenshot_key, '' FROM manual_apply_items WHERE user_id = @user
		) f WHERE key <> '' GROUP BY key ORDER BY 2, 1`, sql.Named("user", userId)).Scan(&out).Error

	return out, failure(ctx, "listing the files", err)
}

func (u accountRepository) Delete(ctx context.Context, user entity.User, tx *gorm.DB) httperror.AppError {
	for _, q := range []struct {
		sql string
		arg string
	}{
		{"DELETE FROM salary_bands WHERE user_id = ?", user.ID}, // has no foreign key
		{"UPDATE companies SET added_by_user_id = NULL WHERE added_by_user_id = ?", user.ID},
		{"DELETE FROM invites WHERE email = ?", user.Email},
		{"DELETE FROM users WHERE id = ?", user.ID}, // everything else goes with it
	} {
		if err := tx.WithContext(ctx).Exec(q.sql, q.arg).Error; err != nil {
			return failure(ctx, "deleting the account", err)
		}
	}

	return nil
}
