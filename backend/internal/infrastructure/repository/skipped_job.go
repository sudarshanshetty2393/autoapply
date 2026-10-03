package repository

import (
	"context"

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

type SkippedJobRepository interface {
	UpsertMany(ctx context.Context, skips []entity.SkippedJob, db *gorm.DB) httperror.AppError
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
