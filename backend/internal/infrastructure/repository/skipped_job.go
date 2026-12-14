package repository

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

const skipBatchSize = 500

type SkipFilter struct {
	UserId          string
	Stage           string
	SearchProfileId string
	Limit           int
	Offset          int
}

type SkipRow struct {
	entity.SkippedJob
	JobTitle    string
	CompanyName string
}

// SkipCount is how many jobs one reason skipped for a user's search on one day (title skips are counted, not kept).
type SkipCount struct {
	UserId          string
	SearchProfileId string
	Day             time.Time
	Reason          string
	Jobs            int
}

type SkippedJobRepository interface {
	UpsertMany(ctx context.Context, skips []entity.SkippedJob, db *gorm.DB) httperror.AppError
	AddCounts(ctx context.Context, counts []SkipCount, db *gorm.DB) httperror.AppError
	Counts(ctx context.Context, userId string, searchProfileId string, since time.Time, db *gorm.DB) ([]SkipCount, httperror.AppError)
	// Prune deletes skips not updated since before, and keeps only the newest keepPerUser of one stage per user
	Prune(
		ctx context.Context, before time.Time, stage string, keepPerUser int, countsBefore time.Time, db *gorm.DB,
	) (int64, httperror.AppError)
	// TrimStage keeps only the newest keep skips of one stage for one user
	TrimStage(ctx context.Context, userId string, stage string, keep int, db *gorm.DB) httperror.AppError
	DeleteForJob(ctx context.Context, userId string, jobId string, searchProfileId string, db *gorm.DB) httperror.AppError
	DeleteAllForUser(ctx context.Context, userId string, db *gorm.DB) httperror.AppError
	List(ctx context.Context, filter SkipFilter, db *gorm.DB) ([]SkipRow, int64, httperror.AppError)
}

type skippedJobRepository struct {
	DB *gorm.DB
}

func NewSkippedJobRepository(db *gorm.DB) SkippedJobRepository {
	return &skippedJobRepository{
		DB: db,
	}
}

// UpsertMany records (or updates) why jobs were skipped, in batches.
func (u skippedJobRepository) UpsertMany(ctx context.Context, skips []entity.SkippedJob, db *gorm.DB) httperror.AppError {
	tx := u.DB
	if db != nil {
		tx = db
	}

	if len(skips) == 0 {
		return nil
	}

	err := tx.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "user_id"}, {Name: "job_id"}, {Name: "search_profile_id"}},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"stage": gorm.Expr("excluded.stage"), "reason": gorm.Expr("excluded.reason"),
			"updated_at": gorm.Expr("excluded.updated_at"), "deleted_at": nil,
		}),
	}).CreateInBatches(&skips, skipBatchSize).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "saving %d skipped jobs failed: %v", len(skips), err)
		return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "saving skipped jobs failed")
	}

	return nil
}

// AddCounts adds to the day's counts per reason.
func (u skippedJobRepository) AddCounts(ctx context.Context, counts []SkipCount, db *gorm.DB) httperror.AppError {
	tx := u.DB
	if db != nil {
		tx = db
	}

	for _, c := range counts {
		err := tx.WithContext(ctx).Exec(`INSERT INTO skip_counts (user_id, search_profile_id, day, reason, jobs) VALUES (?, ?, ?, ?, ?)
			ON CONFLICT (user_id, search_profile_id, day, reason) DO UPDATE SET jobs = skip_counts.jobs + excluded.jobs`,
			c.UserId, c.SearchProfileId, c.Day, c.Reason, c.Jobs).Error
		if err != nil {
			logger.GetLogger().ErrorCtx(ctx, "saving skip counts failed: %v", err)
			return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "saving skip counts failed")
		}
	}

	return nil
}

// Counts sums each reason's counts since a day, for one search or all of the user's ("" profile id).
func (u skippedJobRepository) Counts(
	ctx context.Context, userId string, searchProfileId string, since time.Time, db *gorm.DB,
) ([]SkipCount, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	query := tx.WithContext(ctx).Table("skip_counts").Select("reason, SUM(jobs) AS jobs").
		Where("user_id = ? AND day >= ?", userId, since)
	if searchProfileId != "" {
		query = query.Where("search_profile_id = ?", searchProfileId)
	}

	var rows []SkipCount
	if err := query.Group("reason").Order("jobs DESC").Scan(&rows).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "reading skip counts failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "reading skip counts failed")
	}

	return rows, nil
}

// Prune keeps the skip log small: rows not updated since before go, one stage keeps only its newest rows per user,
// and counts older than countsBefore go.
func (u skippedJobRepository) Prune(
	ctx context.Context, before time.Time, stage string, keepPerUser int, countsBefore time.Time, db *gorm.DB,
) (int64, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	old := tx.WithContext(ctx).Unscoped().Where("updated_at < ?", before).Delete(&entity.SkippedJob{})
	if old.Error != nil {
		logger.GetLogger().ErrorCtx(ctx, "pruning old skips failed: %v", old.Error)
		return 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "pruning skipped jobs failed")
	}

	extra := tx.WithContext(ctx).Exec(`DELETE FROM skipped_jobs WHERE id IN (
		SELECT id FROM (
			SELECT id, row_number() OVER (PARTITION BY user_id ORDER BY updated_at DESC) AS n FROM skipped_jobs WHERE stage = ?
		) ranked WHERE n > ?)`, stage, keepPerUser)
	if extra.Error != nil {
		logger.GetLogger().ErrorCtx(ctx, "trimming %s skips failed: %v", stage, extra.Error)
		return 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "pruning skipped jobs failed")
	}

	if err := tx.WithContext(ctx).Exec(`DELETE FROM skip_counts WHERE day < ?`, countsBefore).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "pruning skip counts failed: %v", err)
		return 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "pruning skipped jobs failed")
	}

	return old.RowsAffected + extra.RowsAffected, nil
}

func (u skippedJobRepository) TrimStage(ctx context.Context, userId string, stage string, keep int, db *gorm.DB) httperror.AppError {
	tx := u.DB
	if db != nil {
		tx = db
	}

	err := tx.WithContext(ctx).Exec(`DELETE FROM skipped_jobs WHERE id IN (
		SELECT id FROM skipped_jobs WHERE user_id = ? AND stage = ? ORDER BY updated_at DESC, id OFFSET ?)`, userId, stage, keep).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "trimming %s skips for user %s failed: %v", stage, userId, err)
		return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "pruning skipped jobs failed")
	}

	return nil
}

func (u skippedJobRepository) DeleteForJob(
	ctx context.Context, userId string, jobId string, searchProfileId string, db *gorm.DB,
) httperror.AppError {
	tx := u.DB
	if db != nil {
		tx = db
	}

	err := tx.WithContext(ctx).Unscoped().Where("user_id = ? AND job_id = ? AND search_profile_id = ?", userId, jobId, searchProfileId).
		Delete(&entity.SkippedJob{}).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "clearing skip failed: %v", err)
		return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "clearing skipped job failed")
	}

	return nil
}

func (u skippedJobRepository) DeleteAllForUser(ctx context.Context, userId string, db *gorm.DB) httperror.AppError {
	tx := u.DB
	if db != nil {
		tx = db
	}

	if err := tx.WithContext(ctx).Exec(`DELETE FROM skip_counts WHERE user_id = ?`, userId).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "clearing skip counts for user %s failed: %v", userId, err)
		return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "clearing skipped jobs failed")
	}

	if err := tx.WithContext(ctx).Unscoped().Where("user_id = ?", userId).Delete(&entity.SkippedJob{}).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "clearing skips for user %s failed: %v", userId, err)
		return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "clearing skipped jobs failed")
	}

	return nil
}

func (u skippedJobRepository) List(ctx context.Context, filter SkipFilter, db *gorm.DB) ([]SkipRow, int64, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	query := tx.WithContext(ctx).Table("skipped_jobs s").
		Joins("JOIN jobs j ON j.id = s.job_id").Joins("JOIN companies c ON c.id = j.company_id").
		Where("s.user_id = ? AND s.deleted_at IS NULL", filter.UserId)

	if filter.Stage != "" {
		query = query.Where("s.stage = ?", filter.Stage)
	}
	if filter.SearchProfileId != "" {
		query = query.Where("s.search_profile_id = ?", filter.SearchProfileId)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "counting skipped jobs failed: %v", err)
		return nil, 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "listing skipped jobs failed")
	}

	var rows []SkipRow
	err := query.Select("s.*, j.title AS job_title, c.name AS company_name").Order("s.updated_at desc").
		Limit(filter.Limit).Offset(filter.Offset).Scan(&rows).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "listing skipped jobs failed: %v", err)
		return nil, 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "listing skipped jobs failed")
	}

	return rows, total, nil
}
