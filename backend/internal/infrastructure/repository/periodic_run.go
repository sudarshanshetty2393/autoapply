package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

// PeriodicRunRepository remembers when each scheduled job last ran: the worker works in bursts, so it decides
// itself what is due at the start of each one.
type PeriodicRunRepository interface {
	LastRuns(ctx context.Context, db *gorm.DB) (map[string]time.Time, httperror.AppError)
	Touch(ctx context.Context, kind string, at time.Time, db *gorm.DB) httperror.AppError
}

type periodicRunRepository struct {
	DB *gorm.DB
}

func NewPeriodicRunRepository(db *gorm.DB) PeriodicRunRepository {
	return &periodicRunRepository{DB: db}
}

func (u periodicRunRepository) LastRuns(ctx context.Context, db *gorm.DB) (map[string]time.Time, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var rows []struct {
		Kind      string
		LastRunAt time.Time
	}
	if err := tx.WithContext(ctx).Raw(`SELECT kind, last_run_at FROM periodic_runs`).Scan(&rows).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "reading periodic runs failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "reading periodic runs failed")
	}

	runs := make(map[string]time.Time, len(rows))
	for _, r := range rows {
		runs[r.Kind] = r.LastRunAt
	}

	return runs, nil
}

func (u periodicRunRepository) Touch(ctx context.Context, kind string, at time.Time, db *gorm.DB) httperror.AppError {
	tx := u.DB
	if db != nil {
		tx = db
	}

	err := tx.WithContext(ctx).Exec(`INSERT INTO periodic_runs (kind, last_run_at) VALUES (?, ?)
		ON CONFLICT (kind) DO UPDATE SET last_run_at = excluded.last_run_at`, kind, at).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "saving periodic run %s failed: %v", kind, err)
		return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "saving periodic run failed")
	}

	return nil
}
