package repository

import (
	"context"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

// SavedJobRepository keeps the jobs a user saved for later.
type SavedJobRepository interface {
	Set(ctx context.Context, userId string, jobId string, saved bool, db *gorm.DB) httperror.AppError
	// Among returns which of these jobs the user saved
	Among(ctx context.Context, userId string, jobIds []string, db *gorm.DB) (map[string]bool, httperror.AppError)
}

type savedJobRepository struct {
	DB *gorm.DB
}

func NewSavedJobRepository(db *gorm.DB) SavedJobRepository {
	return &savedJobRepository{DB: db}
}

func (u savedJobRepository) Set(ctx context.Context, userId string, jobId string, saved bool, db *gorm.DB) httperror.AppError {
	tx := u.DB
	if db != nil {
		tx = db
	}

	sql := `INSERT INTO saved_jobs (user_id, job_id, created_at) VALUES (?, ?, now()) ON CONFLICT DO NOTHING`
	if !saved {
		sql = `DELETE FROM saved_jobs WHERE user_id = ? AND job_id = ?`
	}
	if err := tx.WithContext(ctx).Exec(sql, userId, jobId).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "saving job %s for later failed: %v", jobId, err)
		return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "saving the job failed")
	}

	return nil
}

func (u savedJobRepository) Among(
	ctx context.Context, userId string, jobIds []string, db *gorm.DB,
) (map[string]bool, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	out := map[string]bool{}
	if len(jobIds) == 0 {
		return out, nil
	}
	var ids []string
	err := tx.WithContext(ctx).Raw(`SELECT job_id FROM saved_jobs WHERE user_id = ? AND job_id IN ?`, userId, jobIds).Scan(&ids).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "reading saved jobs failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "reading saved jobs failed")
	}
	for _, id := range ids {
		out[id] = true
	}

	return out, nil
}
