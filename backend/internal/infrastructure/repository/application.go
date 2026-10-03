package repository

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/applicationoriginenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/applicationstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

type ApplicationFilter struct {
	UserId   string
	Company  string
	Status   applicationstatusenum.ApplicationStatus
	ResumeId string
	From     *time.Time
	To       *time.Time
	DryRun   *bool
	Limit    int
	Offset   int
}

// ApplicationListRow is an application with its resume's name and version number.
type ApplicationListRow struct {
	entity.Application
	ResumeName string
	VersionNo  int
}

// CountRow is a count grouped by one key (a day, a resume, a tier).
type CountRow struct {
	Key       string
	Total     int64
	Responded int64
}

type ApplicationRepository interface {
	Save(ctx context.Context, application entity.Application, db *gorm.DB) (entity.Application, httperror.AppError)
	GetById(ctx context.Context, userId string, id string, db *gorm.DB) (*entity.Application, httperror.AppError)
	GetByAttemptId(ctx context.Context, attemptId string, db *gorm.DB) (*entity.Application, httperror.AppError)
	List(ctx context.Context, filter ApplicationFilter, db *gorm.DB) ([]ApplicationListRow, int64, httperror.AppError)
	CountSince(ctx context.Context, userId string, origins []applicationoriginenum.ApplicationOrigin, since *time.Time, db *gorm.DB) (
		int64, httperror.AppError)
	CountBy(ctx context.Context, userId string, groupExpr string, since time.Time, dryRun bool, db *gorm.DB) ([]CountRow, httperror.AppError)
}

type applicationRepository struct {
	DB *gorm.DB
}

func NewApplicationRepository(db *gorm.DB) ApplicationRepository {
	return &applicationRepository{
		DB: db,
	}
}

func (u applicationRepository) Save(
	ctx context.Context, application entity.Application, db *gorm.DB,
) (entity.Application, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	if err := tx.WithContext(ctx).Save(&application).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "saving application %s failed: %v", application.ID, err)
		return entity.Application{}, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "saving application failed")
	}

	return application, nil
}

func (u applicationRepository) GetById(
	ctx context.Context, userId string, id string, db *gorm.DB,
) (*entity.Application, httperror.AppError) {
	return u.getOne(ctx, db, "id = ? AND user_id = ?", id, userId)
}

func (u applicationRepository) GetByAttemptId(
	ctx context.Context, attemptId string, db *gorm.DB,
) (*entity.Application, httperror.AppError) {
	return u.getOne(ctx, db, "attempt_id = ?", attemptId)
}

// List returns the newest applications first.
func (u applicationRepository) List(
	ctx context.Context, filter ApplicationFilter, db *gorm.DB,
) ([]ApplicationListRow, int64, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	query := tx.WithContext(ctx).Table("applications a").
		Joins("JOIN resumes r ON r.id = a.resume_id").
		Joins("JOIN resume_versions v ON v.id = a.resume_version_id").
		Where("a.user_id = ? AND a.deleted_at IS NULL", filter.UserId)

	if filter.Company != "" {
		query = query.Where("a.company_name ILIKE ?", "%"+filter.Company+"%")
	}
	if filter.Status != "" {
		query = query.Where("a.status = ?", filter.Status)
	}
	if filter.ResumeId != "" {
		query = query.Where("a.resume_id = ?", filter.ResumeId)
	}
	if filter.From != nil {
		query = query.Where("a.applied_at >= ?", *filter.From)
	}
	if filter.To != nil {
		query = query.Where("a.applied_at < ?", *filter.To)
	}
	if filter.DryRun != nil {
		query = query.Where("a.is_dry_run = ?", *filter.DryRun)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "counting applications failed: %v", err)
		return nil, 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "listing applications failed")
	}

	var rows []ApplicationListRow
	err := query.Select("a.*, r.name AS resume_name, v.version_no AS version_no").
		Order("a.applied_at desc").Limit(filter.Limit).Offset(filter.Offset).Scan(&rows).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "listing applications failed: %v", err)
		return nil, 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "listing applications failed")
	}

	return rows, total, nil
}

// CountSince counts applications of the given origins (all when empty) since a time (all time when nil).
func (u applicationRepository) CountSince(
	ctx context.Context, userId string, origins []applicationoriginenum.ApplicationOrigin, since *time.Time, db *gorm.DB,
) (int64, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	query := tx.WithContext(ctx).Model(&entity.Application{}).Where("user_id = ?", userId)
	if len(origins) > 0 {
		query = query.Where("origin IN ?", origins)
	}
	if since != nil {
		query = query.Where("applied_at >= ?", *since)
	}

	var count int64
	if err := query.Count(&count).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "counting applications of user %s failed: %v", userId, err)
		return 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "counting applications failed")
	}

	return count, nil
}

// CountBy groups applications since a time by a SQL expression (a fixed expression from the
// service, never user input), counting all and those the company responded to.
func (u applicationRepository) CountBy(
	ctx context.Context, userId string, groupExpr string, since time.Time, dryRun bool, db *gorm.DB,
) ([]CountRow, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var rows []CountRow

	err := tx.WithContext(ctx).Table("applications a").
		Select(groupExpr+" AS key, count(*) AS total, count(*) FILTER (WHERE a.status IN ?) AS responded", applicationstatusenum.Responded).
		Where("a.user_id = ? AND a.deleted_at IS NULL AND a.applied_at >= ? AND a.is_dry_run = ?", userId, since, dryRun).
		Group("key").Order("key").Scan(&rows).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "counting applications by %s failed: %v", groupExpr, err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "counting applications failed")
	}

	return rows, nil
}

func (u applicationRepository) getOne(
	ctx context.Context, db *gorm.DB, query string, args ...interface{},
) (*entity.Application, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var application entity.Application

	if err := tx.WithContext(ctx).Where(query, args...).First(&application).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		logger.GetLogger().ErrorCtx(ctx, "getting application failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting application failed")
	}

	return &application, nil
}
