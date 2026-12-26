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

// FitReviewRepository keeps the AI's fit reviews (one per user, job and resume version).
type FitReviewRepository interface {
	// Save stores a review; a second review of the same user, job and version replaces the first
	Save(ctx context.Context, review entity.FitReview, db *gorm.DB) httperror.AppError
	// ForJobs returns the user's reviews of these jobs, keyed by FitKey(jobId, resumeVersionId)
	ForJobs(ctx context.Context, userId string, jobIds []string, db *gorm.DB) (map[string]entity.FitReview, httperror.AppError)
	// Scores returns the user's review scores for a resume version, by job
	Scores(ctx context.Context, userId string, resumeVersionId string, db *gorm.DB) (map[string]int, httperror.AppError)
	Get(ctx context.Context, userId string, jobId string, resumeVersionId string, db *gorm.DB) (*entity.FitReview, httperror.AppError)
	// CountSince counts the user's reviews made since a time (the monthly limit)
	CountSince(ctx context.Context, userId string, since time.Time, db *gorm.DB) (int64, httperror.AppError)
}

// FitKey names a review within one user's reviews.
func FitKey(jobId string, resumeVersionId string) string {
	return jobId + "/" + resumeVersionId
}

type fitReviewRepository struct {
	DB *gorm.DB
}

func NewFitReviewRepository(db *gorm.DB) FitReviewRepository {
	return &fitReviewRepository{DB: db}
}

func (u fitReviewRepository) Save(ctx context.Context, review entity.FitReview, db *gorm.DB) httperror.AppError {
	tx := u.DB
	if db != nil {
		tx = db
	}

	err := tx.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}, {Name: "job_id"}, {Name: "resume_version_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"score", "verdict", "reasons", "gaps", "provider", "updated_at"}),
	}).Create(&review).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "saving fit review for user %s job %s failed: %v", review.UserId, review.JobId, err)
		return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "saving fit review failed")
	}

	return nil
}

func (u fitReviewRepository) ForJobs(
	ctx context.Context, userId string, jobIds []string, db *gorm.DB,
) (map[string]entity.FitReview, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	out := map[string]entity.FitReview{}
	if len(jobIds) == 0 {
		return out, nil
	}

	var rows []entity.FitReview
	if err := tx.WithContext(ctx).Where("user_id = ? AND job_id IN ?", userId, jobIds).Find(&rows).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "reading fit reviews for user %s failed: %v", userId, err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "reading fit reviews failed")
	}
	for _, r := range rows {
		out[FitKey(r.JobId, r.ResumeVersionId)] = r
	}

	return out, nil
}

func (u fitReviewRepository) Get(
	ctx context.Context, userId string, jobId string, resumeVersionId string, db *gorm.DB,
) (*entity.FitReview, httperror.AppError) {
	reviews, err := u.ForJobs(ctx, userId, []string{jobId}, db)
	if err != nil {
		return nil, err
	}
	if r, ok := reviews[FitKey(jobId, resumeVersionId)]; ok {
		return &r, nil
	}

	return nil, nil
}

func (u fitReviewRepository) CountSince(ctx context.Context, userId string, since time.Time, db *gorm.DB) (int64, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var n int64
	err := tx.WithContext(ctx).Model(&entity.FitReview{}).Where("user_id = ? AND created_at >= ?", userId, since).Count(&n).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "counting fit reviews for user %s failed: %v", userId, err)
		return 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "counting fit reviews failed")
	}

	return n, nil
}

func (u fitReviewRepository) Scores(
	ctx context.Context, userId string, resumeVersionId string, db *gorm.DB,
) (map[string]int, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var rows []entity.FitReview
	err := tx.WithContext(ctx).Select("job_id", "score").Where("user_id = ? AND resume_version_id = ?", userId, resumeVersionId).
		Find(&rows).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "getting review scores for user %s failed: %v", userId, err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting fit reviews failed")
	}

	out := make(map[string]int, len(rows))
	for _, r := range rows {
		out[r.JobId] = r.Score
	}

	return out, nil
}
