package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

// FeatureUsageRepository counts uses of metered features per user and day.
type FeatureUsageRepository interface {
	// Take uses one of the day's limit: false (and nothing counted) when the limit is already used up
	Take(ctx context.Context, userId string, feature string, day time.Time, limit int, db *gorm.DB) (bool, httperror.AppError)
	// GiveBack returns one use (the feature failed, so it shouldn't count)
	GiveBack(ctx context.Context, userId string, feature string, day time.Time, db *gorm.DB) httperror.AppError
	// Used is how many uses the day has had
	Used(ctx context.Context, userId string, feature string, day time.Time, db *gorm.DB) (int, httperror.AppError)
	// DeleteBefore removes days older than the given one
	DeleteBefore(ctx context.Context, day time.Time, db *gorm.DB) (int64, httperror.AppError)
}

type featureUsageRepository struct {
	DB *gorm.DB
}

func NewFeatureUsageRepository(db *gorm.DB) FeatureUsageRepository {
	return &featureUsageRepository{DB: db}
}

const dayFormat = "2006-01-02"

func (u featureUsageRepository) tx(db *gorm.DB) *gorm.DB {
	if db != nil {
		return db
	}

	return u.DB
}

func (u featureUsageRepository) Take(
	ctx context.Context, userId string, feature string, day time.Time, limit int, db *gorm.DB,
) (bool, httperror.AppError) {
	// one statement, so two requests at once can't both take the last use
	var counts []int
	err := u.tx(db).WithContext(ctx).Raw(`
		INSERT INTO feature_usage (user_id, feature, day, count) VALUES (?, ?, ?, 1)
		ON CONFLICT (user_id, feature, day) DO UPDATE SET count = feature_usage.count + 1
		WHERE feature_usage.count < ?
		RETURNING count`, userId, feature, day.Format(dayFormat), limit).Scan(&counts).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "counting %s use failed: %v", feature, err)
		return false, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "counting usage failed")
	}

	return len(counts) == 1 && counts[0] <= limit, nil
}

func (u featureUsageRepository) GiveBack(
	ctx context.Context, userId string, feature string, day time.Time, db *gorm.DB,
) httperror.AppError {
	err := u.tx(db).WithContext(ctx).Exec(
		`UPDATE feature_usage SET count = count - 1 WHERE user_id = ? AND feature = ? AND day = ? AND count > 0`,
		userId, feature, day.Format(dayFormat)).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "returning %s use failed: %v", feature, err)
		return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "counting usage failed")
	}

	return nil
}

func (u featureUsageRepository) Used(
	ctx context.Context, userId string, feature string, day time.Time, db *gorm.DB,
) (int, httperror.AppError) {
	var used int
	err := u.tx(db).WithContext(ctx).Raw(
		`SELECT COALESCE(max(count), 0) FROM feature_usage WHERE user_id = ? AND feature = ? AND day = ?`,
		userId, feature, day.Format(dayFormat)).Scan(&used).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "reading %s use failed: %v", feature, err)
		return 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "reading usage failed")
	}

	return used, nil
}

func (u featureUsageRepository) DeleteBefore(ctx context.Context, day time.Time, db *gorm.DB) (int64, httperror.AppError) {
	res := u.tx(db).WithContext(ctx).Exec(`DELETE FROM feature_usage WHERE day < ?`, day.Format(dayFormat))
	if res.Error != nil {
		logger.GetLogger().ErrorCtx(ctx, "deleting old usage failed: %v", res.Error)
		return 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "deleting usage failed")
	}

	return res.RowsAffected, nil
}
