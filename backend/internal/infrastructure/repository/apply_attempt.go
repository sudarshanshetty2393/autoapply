package repository

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/attemptstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

type ApplyAttemptRepository interface {
	Save(ctx context.Context, attempt entity.ApplyAttempt, db *gorm.DB) (entity.ApplyAttempt, httperror.AppError)
	GetById(ctx context.Context, id string, db *gorm.DB) (*entity.ApplyAttempt, httperror.AppError)
	LockUserJob(ctx context.Context, userId string, jobId string, db *gorm.DB) (bool, httperror.AppError)
	HasRunningOrSubmitted(ctx context.Context, userId string, jobId string, db *gorm.DB) (bool, httperror.AppError)
	GetStale(ctx context.Context, startedBefore time.Time, db *gorm.DB) ([]entity.ApplyAttempt, httperror.AppError)
	CountDoneSince(ctx context.Context, userId string, since *time.Time, db *gorm.DB) (int64, httperror.AppError)
	CountByStatusSince(ctx context.Context, userId string, status attemptstatusenum.AttemptStatus, since time.Time, db *gorm.DB) (
		int64, httperror.AppError)
	CountDoneByCompanySince(ctx context.Context, userId string, since time.Time, db *gorm.DB) (map[string]int, httperror.AppError)
	LastLive(ctx context.Context, userId string, limit int, db *gorm.DB) ([]entity.ApplyAttempt, httperror.AppError)
	LatestForMatch(ctx context.Context, userId string, matchId string, db *gorm.DB) (*entity.ApplyAttempt, httperror.AppError)
}

type applyAttemptRepository struct {
	DB *gorm.DB
}

func NewApplyAttemptRepository(db *gorm.DB) ApplyAttemptRepository {
	return &applyAttemptRepository{
		DB: db,
	}
}

func (u applyAttemptRepository) Save(
	ctx context.Context, attempt entity.ApplyAttempt, db *gorm.DB,
) (entity.ApplyAttempt, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	if err := tx.WithContext(ctx).Save(&attempt).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "saving apply attempt %s failed: %v", attempt.ID, err)
		return entity.ApplyAttempt{}, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "saving apply attempt failed")
	}

	return attempt, nil
}

func (u applyAttemptRepository) GetById(ctx context.Context, id string, db *gorm.DB) (*entity.ApplyAttempt, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var attempt entity.ApplyAttempt

	if err := tx.WithContext(ctx).Where("id = ?", id).First(&attempt).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		logger.GetLogger().ErrorCtx(ctx, "getting apply attempt %s failed: %v", id, err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting apply attempt failed")
	}

	return &attempt, nil
}

// LockUserJob takes a transaction-scoped advisory lock for one user and job; false if another
// worker holds it. Must be called inside a transaction.
func (u applyAttemptRepository) LockUserJob(ctx context.Context, userId string, jobId string, db *gorm.DB) (bool, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var locked bool

	err := tx.WithContext(ctx).Raw("SELECT pg_try_advisory_xact_lock(hashtextextended(?, 0))", "apply:"+userId+":"+jobId).
		Scan(&locked).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "locking application of user %s for job %s failed: %v", userId, jobId, err)
		return false, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "locking application failed")
	}

	return locked, nil
}

// HasRunningOrSubmitted is true when an attempt is running or a real (not dry-run) one finished.
func (u applyAttemptRepository) HasRunningOrSubmitted(
	ctx context.Context, userId string, jobId string, db *gorm.DB,
) (bool, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var count int64

	err := tx.WithContext(ctx).Model(&entity.ApplyAttempt{}).
		Where("user_id = ? AND job_id = ? AND (status = ? OR (status = ? AND NOT is_dry_run))",
			userId, jobId, attemptstatusenum.STARTED, attemptstatusenum.DONE).
		Count(&count).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "checking attempts of user %s for job %s failed: %v", userId, jobId, err)
		return false, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "checking apply attempts failed")
	}

	return count > 0, nil
}

// GetStale returns attempts still STARTED long after they should have finished (worker crash).
func (u applyAttemptRepository) GetStale(
	ctx context.Context, startedBefore time.Time, db *gorm.DB,
) ([]entity.ApplyAttempt, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var attempts []entity.ApplyAttempt

	err := tx.WithContext(ctx).Where("status = ? AND started_at < ?", attemptstatusenum.STARTED, startedBefore).
		Find(&attempts).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "getting stale apply attempts failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting apply attempts failed")
	}

	return attempts, nil
}

// CountDoneSince counts finished applications (dry runs included, manual test runs excluded)
// for the daily, hourly and total limits; since nil counts all.
func (u applyAttemptRepository) CountDoneSince(
	ctx context.Context, userId string, since *time.Time, db *gorm.DB,
) (int64, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	query := tx.WithContext(ctx).Model(&entity.ApplyAttempt{}).
		Where("user_id = ? AND status = ? AND NOT manual", userId, attemptstatusenum.DONE)
	if since != nil {
		query = query.Where("finished_at >= ?", *since)
	}

	var count int64
	if err := query.Count(&count).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "counting applications of user %s failed: %v", userId, err)
		return 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "counting applications failed")
	}

	return count, nil
}

// CountByStatusSince counts the bot's (not manual) attempts that ended in a status since a time.
func (u applyAttemptRepository) CountByStatusSince(
	ctx context.Context, userId string, status attemptstatusenum.AttemptStatus, since time.Time, db *gorm.DB,
) (int64, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var count int64

	err := tx.WithContext(ctx).Model(&entity.ApplyAttempt{}).
		Where("user_id = ? AND status = ? AND NOT manual AND finished_at >= ?", userId, status, since).Count(&count).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "counting %s attempts of user %s failed: %v", status, userId, err)
		return 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "counting apply attempts failed")
	}

	return count, nil
}

func (u applyAttemptRepository) CountDoneByCompanySince(
	ctx context.Context, userId string, since time.Time, db *gorm.DB,
) (map[string]int, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var rows []struct {
		CompanyId string
		Count     int
	}

	err := tx.WithContext(ctx).Model(&entity.ApplyAttempt{}).Select("company_id, count(*) AS count").
		Where("user_id = ? AND status = ? AND NOT manual AND finished_at >= ?", userId, attemptstatusenum.DONE, since).
		Group("company_id").Scan(&rows).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "counting applications per company failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "counting applications failed")
	}

	result := map[string]int{}
	for _, r := range rows {
		result[r.CompanyId] = r.Count
	}

	return result, nil
}

// LastLive returns the user's latest finished real submissions (not dry runs), newest first.
func (u applyAttemptRepository) LastLive(
	ctx context.Context, userId string, limit int, db *gorm.DB,
) ([]entity.ApplyAttempt, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var attempts []entity.ApplyAttempt

	err := tx.WithContext(ctx).
		Where("user_id = ? AND NOT is_dry_run AND status IN ? AND finished_at IS NOT NULL", userId,
			[]attemptstatusenum.AttemptStatus{attemptstatusenum.DONE, attemptstatusenum.BLOCKED}).
		Order("finished_at DESC").Limit(limit).Find(&attempts).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "getting live attempts of user %s failed: %v", userId, err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting attempts failed")
	}

	return attempts, nil
}

// LatestForMatch returns the match's most recent attempt, or nil.
func (u applyAttemptRepository) LatestForMatch(
	ctx context.Context, userId string, matchId string, db *gorm.DB,
) (*entity.ApplyAttempt, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var attempts []entity.ApplyAttempt

	err := tx.WithContext(ctx).Where("user_id = ? AND match_id = ?", userId, matchId).
		Order("created_at DESC").Limit(1).Find(&attempts).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "getting the latest attempt of match %s failed: %v", matchId, err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting attempts failed")
	}

	if len(attempts) == 0 {
		return nil, nil
	}

	return &attempts[0], nil
}
