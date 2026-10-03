package repository

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/jobstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/queueitemstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/queuereasonenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

type ContinueItemFilter struct {
	UserId string
	Status queueitemstatusenum.QueueItemStatus
	Reason queuereasonenum.QueueReason
	ItemId string
	Limit  int
	Offset int
}

// ContinueItemRow is a queue item joined with its job and company for listing.
type ContinueItemRow struct {
	entity.ContinueItem
	JobTitle    string
	CompanyName string
	ResumeName  string
	VersionNo   int
}

type ContinueItemRepository interface {
	Save(ctx context.Context, item entity.ContinueItem, db *gorm.DB) (entity.ContinueItem, httperror.AppError)
	GetById(ctx context.Context, userId string, id string, db *gorm.DB) (*entity.ContinueItem, httperror.AppError)
	GetOpenByJob(ctx context.Context, userId string, jobId string, db *gorm.DB) (*entity.ContinueItem, httperror.AppError)
	GetOpenWaitingOn(ctx context.Context, userId string, questionId string, db *gorm.DB) ([]entity.ContinueItem, httperror.AppError)
	List(ctx context.Context, filter ContinueItemFilter, db *gorm.DB) ([]ContinueItemRow, int64, httperror.AppError)
	CountOpen(ctx context.Context, userId string, db *gorm.DB) (int64, httperror.AppError)
	ExpireForClosedJobs(ctx context.Context, now time.Time, db *gorm.DB) (int64, httperror.AppError)
}

type continueItemRepository struct {
	DB *gorm.DB
}

func NewContinueItemRepository(db *gorm.DB) ContinueItemRepository {
	return &continueItemRepository{
		DB: db,
	}
}

func (u continueItemRepository) Save(ctx context.Context, item entity.ContinueItem, db *gorm.DB) (entity.ContinueItem, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	if err := tx.WithContext(ctx).Save(&item).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "saving queue item %s failed: %v", item.ID, err)
		return entity.ContinueItem{}, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "saving queue item failed")
	}

	return item, nil
}

func (u continueItemRepository) GetById(
	ctx context.Context, userId string, id string, db *gorm.DB,
) (*entity.ContinueItem, httperror.AppError) {
	return u.getOne(ctx, db, "id = ? AND user_id = ?", id, userId)
}

func (u continueItemRepository) GetOpenByJob(
	ctx context.Context, userId string, jobId string, db *gorm.DB,
) (*entity.ContinueItem, httperror.AppError) {
	return u.getOne(ctx, db, "user_id = ? AND job_id = ? AND status = ?", userId, jobId, queueitemstatusenum.OPEN)
}

// GetOpenWaitingOn returns open items that wait for an answer to this question.
func (u continueItemRepository) GetOpenWaitingOn(
	ctx context.Context, userId string, questionId string, db *gorm.DB,
) ([]entity.ContinueItem, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var items []entity.ContinueItem

	err := tx.WithContext(ctx).Where("user_id = ? AND status = ? AND ? = ANY(question_ids)", userId, queueitemstatusenum.OPEN, questionId).
		Find(&items).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "getting queue items for question %s failed: %v", questionId, err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting queue items failed")
	}

	return items, nil
}

func (u continueItemRepository) List(
	ctx context.Context, filter ContinueItemFilter, db *gorm.DB,
) ([]ContinueItemRow, int64, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	query := tx.WithContext(ctx).Table("continue_queue q").
		Joins("JOIN jobs j ON j.id = q.job_id").
		Joins("JOIN companies c ON c.id = q.company_id").
		Joins("JOIN resumes r ON r.id = q.resume_id").
		Joins("JOIN resume_versions v ON v.id = q.resume_version_id").
		Where("q.user_id = ? AND q.deleted_at IS NULL", filter.UserId)

	if filter.Status != "" {
		query = query.Where("q.status = ?", filter.Status)
	}
	if filter.Reason != "" {
		query = query.Where("q.reason = ?", filter.Reason)
	}
	if filter.ItemId != "" {
		query = query.Where("q.id = ?", filter.ItemId)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "counting queue items failed: %v", err)
		return nil, 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "listing queue items failed")
	}

	var rows []ContinueItemRow
	err := query.Select("q.*, j.title AS job_title, c.name AS company_name, r.name AS resume_name, v.version_no AS version_no").
		Order("q.created_at desc").Limit(filter.Limit).Offset(filter.Offset).Scan(&rows).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "listing queue items failed: %v", err)
		return nil, 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "listing queue items failed")
	}

	return rows, total, nil
}

func (u continueItemRepository) CountOpen(ctx context.Context, userId string, db *gorm.DB) (int64, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var count int64

	err := tx.WithContext(ctx).Model(&entity.ContinueItem{}).Where("user_id = ? AND status = ?", userId, queueitemstatusenum.OPEN).
		Count(&count).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "counting open queue items failed: %v", err)
		return 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "counting queue items failed")
	}

	return count, nil
}

// ExpireForClosedJobs closes open items whose job posting has closed.
func (u continueItemRepository) ExpireForClosedJobs(ctx context.Context, now time.Time, db *gorm.DB) (int64, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	result := tx.WithContext(ctx).Model(&entity.ContinueItem{}).
		Where("status = ? AND job_id IN (SELECT id FROM jobs WHERE status = ?)", queueitemstatusenum.OPEN, jobstatusenum.CLOSED).
		Updates(map[string]interface{}{"status": queueitemstatusenum.EXPIRED, "resolved_at": now})
	if result.Error != nil {
		logger.GetLogger().ErrorCtx(ctx, "expiring queue items failed: %v", result.Error)
		return 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "expiring queue items failed")
	}

	return result.RowsAffected, nil
}

func (u continueItemRepository) getOne(
	ctx context.Context, db *gorm.DB, query string, args ...interface{},
) (*entity.ContinueItem, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var item entity.ContinueItem

	if err := tx.WithContext(ctx).Where(query, args...).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		logger.GetLogger().ErrorCtx(ctx, "getting queue item failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting queue item failed")
	}

	return &item, nil
}
