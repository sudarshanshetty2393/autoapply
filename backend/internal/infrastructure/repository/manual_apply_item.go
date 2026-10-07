package repository

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/jobstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/manualreasonenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/manualstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

type ManualApplyFilter struct {
	UserId   string
	Statuses []manualstatusenum.ManualStatus
	Reason   manualreasonenum.ManualReason
	ItemId   string
	Limit    int
	Offset   int
}

// ManualApplyRow is an item joined with its job, company and resume for listing.
type ManualApplyRow struct {
	entity.ManualApplyItem
	JobTitle    string
	CompanyName string
	ResumeName  string
	VersionNo   int
}

type ManualApplyRepository interface {
	Save(ctx context.Context, item entity.ManualApplyItem, db *gorm.DB) (entity.ManualApplyItem, httperror.AppError)
	GetById(ctx context.Context, userId string, id string, db *gorm.DB) (*entity.ManualApplyItem, httperror.AppError)
	GetByJob(ctx context.Context, userId string, jobId string, db *gorm.DB) (*entity.ManualApplyItem, httperror.AppError)
	GetWaitingOn(ctx context.Context, userId string, questionId string, db *gorm.DB) ([]entity.ManualApplyItem, httperror.AppError)
	List(ctx context.Context, filter ManualApplyFilter, db *gorm.DB) ([]ManualApplyRow, int64, httperror.AppError)
	CountPending(ctx context.Context, userId string, db *gorm.DB) (int64, httperror.AppError)
	ExpireForClosedJobs(ctx context.Context, now time.Time, db *gorm.DB) (int64, httperror.AppError)
	WakeSnoozed(ctx context.Context, now time.Time, db *gorm.DB) (int64, httperror.AppError)
	ArchiveOlderThan(ctx context.Context, cutoff time.Time, now time.Time, db *gorm.DB) (int64, httperror.AppError)
}

type manualApplyRepository struct {
	DB *gorm.DB
}

func NewManualApplyRepository(db *gorm.DB) ManualApplyRepository {
	return &manualApplyRepository{
		DB: db,
	}
}

// priorityOrder: company tier first, then match score, then the freshest posting.
const priorityOrder = "q.tier ASC, q.match_score DESC NULLS LAST, q.job_posted_at DESC NULLS LAST, q.created_at DESC"

func (u manualApplyRepository) Save(
	ctx context.Context, item entity.ManualApplyItem, db *gorm.DB,
) (entity.ManualApplyItem, httperror.AppError) {
	if err := u.tx(db).WithContext(ctx).Save(&item).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "saving manual apply item %s failed: %v", item.ID, err)
		return entity.ManualApplyItem{}, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "saving manual apply item failed")
	}

	return item, nil
}

func (u manualApplyRepository) GetById(
	ctx context.Context, userId string, id string, db *gorm.DB,
) (*entity.ManualApplyItem, httperror.AppError) {
	return u.getOne(ctx, db, "id = ? AND user_id = ?", id, userId)
}

// GetByJob returns the user's item for this job in any status (there is at most one).
func (u manualApplyRepository) GetByJob(
	ctx context.Context, userId string, jobId string, db *gorm.DB,
) (*entity.ManualApplyItem, httperror.AppError) {
	return u.getOne(ctx, db, "user_id = ? AND job_id = ?", userId, jobId)
}

// GetWaitingOn returns items still waiting for the user that need an answer to this question.
func (u manualApplyRepository) GetWaitingOn(
	ctx context.Context, userId string, questionId string, db *gorm.DB,
) ([]entity.ManualApplyItem, httperror.AppError) {
	var items []entity.ManualApplyItem

	err := u.tx(db).WithContext(ctx).
		Where("user_id = ? AND status IN ? AND ? = ANY(question_ids)", userId, manualstatusenum.Waiting, questionId).
		Find(&items).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "getting manual apply items for question %s failed: %v", questionId, err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting manual apply items failed")
	}

	return items, nil
}

func (u manualApplyRepository) List(
	ctx context.Context, filter ManualApplyFilter, db *gorm.DB,
) ([]ManualApplyRow, int64, httperror.AppError) {
	query := u.tx(db).WithContext(ctx).Table("manual_apply_items q").
		Joins("JOIN jobs j ON j.id = q.job_id").
		Joins("JOIN companies c ON c.id = q.company_id").
		Joins("JOIN resumes r ON r.id = q.resume_id").
		Joins("JOIN resume_versions v ON v.id = q.resume_version_id").
		Where("q.user_id = ? AND q.deleted_at IS NULL", filter.UserId)

	if len(filter.Statuses) > 0 {
		query = query.Where("q.status IN ?", filter.Statuses)
	}
	if filter.Reason != "" {
		query = query.Where("q.reason = ?", filter.Reason)
	}
	if filter.ItemId != "" {
		query = query.Where("q.id = ?", filter.ItemId)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "counting manual apply items failed: %v", err)
		return nil, 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "listing manual apply items failed")
	}

	var rows []ManualApplyRow
	err := query.Select("q.*, j.title AS job_title, c.name AS company_name, r.name AS resume_name, v.version_no AS version_no").
		Order(priorityOrder).Limit(filter.Limit).Offset(filter.Offset).Scan(&rows).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "listing manual apply items failed: %v", err)
		return nil, 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "listing manual apply items failed")
	}

	return rows, total, nil
}

func (u manualApplyRepository) CountPending(ctx context.Context, userId string, db *gorm.DB) (int64, httperror.AppError) {
	var count int64

	err := u.tx(db).WithContext(ctx).Model(&entity.ManualApplyItem{}).
		Where("user_id = ? AND status = ?", userId, manualstatusenum.PENDING).Count(&count).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "counting pending manual apply items failed: %v", err)
		return 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "counting manual apply items failed")
	}

	return count, nil
}

// ExpireForClosedJobs closes waiting items whose job posting has closed.
func (u manualApplyRepository) ExpireForClosedJobs(ctx context.Context, now time.Time, db *gorm.DB) (int64, httperror.AppError) {
	return u.move(ctx, db, "expiring",
		u.tx(db).Where("status IN ? AND job_id IN (SELECT id FROM jobs WHERE status = ?)", manualstatusenum.Waiting, jobstatusenum.CLOSED),
		map[string]interface{}{"status": manualstatusenum.EXPIRED, "resolved_at": now, "snooze_until": nil})
}

// WakeSnoozed shows snoozed items again once their snooze ends.
func (u manualApplyRepository) WakeSnoozed(ctx context.Context, now time.Time, db *gorm.DB) (int64, httperror.AppError) {
	return u.move(ctx, db, "waking snoozed",
		u.tx(db).Where("status = ? AND snooze_until <= ?", manualstatusenum.SNOOZED, now),
		map[string]interface{}{"status": manualstatusenum.PENDING, "snooze_until": nil})
}

// ArchiveOlderThan archives waiting items added before the cutoff.
func (u manualApplyRepository) ArchiveOlderThan(
	ctx context.Context, cutoff time.Time, now time.Time, db *gorm.DB,
) (int64, httperror.AppError) {
	return u.move(ctx, db, "archiving",
		u.tx(db).Where("status IN ? AND created_at < ?", manualstatusenum.Waiting, cutoff),
		map[string]interface{}{"status": manualstatusenum.ARCHIVED, "resolved_at": now, "snooze_until": nil})
}

func (u manualApplyRepository) move(
	ctx context.Context, _ *gorm.DB, what string, scope *gorm.DB, updates map[string]interface{},
) (int64, httperror.AppError) {
	result := scope.WithContext(ctx).Model(&entity.ManualApplyItem{}).Updates(updates)
	if result.Error != nil {
		logger.GetLogger().ErrorCtx(ctx, "%s manual apply items failed: %v", what, result.Error)
		return 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, what+" manual apply items failed")
	}

	return result.RowsAffected, nil
}

func (u manualApplyRepository) getOne(
	ctx context.Context, db *gorm.DB, query string, args ...interface{},
) (*entity.ManualApplyItem, httperror.AppError) {
	var item entity.ManualApplyItem

	if err := u.tx(db).WithContext(ctx).Where(query, args...).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		logger.GetLogger().ErrorCtx(ctx, "getting manual apply item failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting manual apply item failed")
	}

	return &item, nil
}

func (u manualApplyRepository) tx(db *gorm.DB) *gorm.DB {
	if db != nil {
		return db
	}

	return u.DB
}
