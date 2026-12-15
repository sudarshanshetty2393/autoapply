package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/resumestateenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

type ResumeRepository interface {
	Save(ctx context.Context, resume entity.Resume, db *gorm.DB) (entity.Resume, httperror.AppError)
	GetById(ctx context.Context, userId string, id string, db *gorm.DB) (*entity.Resume, httperror.AppError)
	GetAllByUserId(ctx context.Context, userId string, db *gorm.DB) ([]entity.Resume, httperror.AppError)
	CountByUserId(ctx context.Context, userId string, db *gorm.DB) (int64, httperror.AppError)
	ClearDefault(ctx context.Context, userId string, db *gorm.DB) httperror.AppError
	GetOldestConfirmedActive(ctx context.Context, userId string, excludeId string, db *gorm.DB) (*entity.Resume, httperror.AppError)
	SoftDelete(ctx context.Context, id string, db *gorm.DB) httperror.AppError
	HardDelete(ctx context.Context, id string, db *gorm.DB) httperror.AppError
	// LockById reads the user's resume with a row lock (SELECT … FOR UPDATE) held until the transaction ends
	LockById(ctx context.Context, userId string, id string, db *gorm.DB) (*entity.Resume, httperror.AppError)
	GetUsableByUserId(ctx context.Context, userId string, db *gorm.DB) ([]entity.Resume, httperror.AppError)
}

type resumeRepository struct {
	DB *gorm.DB
}

func NewResumeRepository(db *gorm.DB) ResumeRepository {
	return &resumeRepository{
		DB: db,
	}
}

func (u resumeRepository) Save(ctx context.Context, resume entity.Resume, db *gorm.DB) (entity.Resume, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	if err := tx.WithContext(ctx).Save(&resume).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "saving resume %s failed: %v", resume.ID, err)
		return entity.Resume{}, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "saving resume failed")
	}

	return resume, nil
}

// GetById returns the user's resume (not deleted), or nil, nil.
func (u resumeRepository) GetById(ctx context.Context, userId string, id string, db *gorm.DB) (*entity.Resume, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var resume entity.Resume

	if err := tx.WithContext(ctx).Where("id = ? AND user_id = ?", id, userId).First(&resume).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		logger.GetLogger().ErrorCtx(ctx, "getting resume %s failed: %v", id, err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting resume failed")
	}

	return &resume, nil
}

// GetAllByUserId lists the user's resumes, default first, then oldest first.
func (u resumeRepository) GetAllByUserId(ctx context.Context, userId string, db *gorm.DB) ([]entity.Resume, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var resumes []entity.Resume

	err := tx.WithContext(ctx).Where("user_id = ?", userId).Order("is_default desc, created_at asc").Find(&resumes).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "getting resumes for user %s failed: %v", userId, err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting resumes failed")
	}

	return resumes, nil
}

// CountByUserId counts used slots (drafts included, deleted excluded).
func (u resumeRepository) CountByUserId(ctx context.Context, userId string, db *gorm.DB) (int64, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var count int64

	if err := tx.WithContext(ctx).Model(&entity.Resume{}).Where("user_id = ?", userId).Count(&count).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "counting resumes failed: %v", err)
		return 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "counting resumes failed")
	}

	return count, nil
}

func (u resumeRepository) ClearDefault(ctx context.Context, userId string, db *gorm.DB) httperror.AppError {
	tx := u.DB
	if db != nil {
		tx = db
	}

	err := tx.WithContext(ctx).Model(&entity.Resume{}).Where("user_id = ? AND is_default = true", userId).
		Update("is_default", false).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "clearing default resume failed: %v", err)
		return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "updating default resume failed")
	}

	return nil
}

func (u resumeRepository) GetOldestConfirmedActive(
	ctx context.Context, userId string, excludeId string, db *gorm.DB,
) (*entity.Resume, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var resume entity.Resume

	err := tx.WithContext(ctx).
		Where("user_id = ? AND id <> ? AND state = ? AND is_active = true", userId, excludeId, resumestateenum.CONFIRMED).
		Order("created_at asc").First(&resume).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		logger.GetLogger().ErrorCtx(ctx, "getting next default resume failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting resume failed")
	}

	return &resume, nil
}

// SoftDelete hides the resume; its versions and files stay for application history.
func (u resumeRepository) SoftDelete(ctx context.Context, id string, db *gorm.DB) httperror.AppError {
	tx := u.DB
	if db != nil {
		tx = db
	}

	if err := tx.WithContext(ctx).Where("id = ?", id).Delete(&entity.Resume{}).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "deleting resume %s failed: %v", id, err)
		return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "deleting resume failed")
	}

	return nil
}

// HardDelete removes a never-confirmed resume row and (by cascade) its versions.
func (u resumeRepository) HardDelete(ctx context.Context, id string, db *gorm.DB) httperror.AppError {
	tx := u.DB
	if db != nil {
		tx = db
	}

	if err := tx.WithContext(ctx).Unscoped().Where("id = ?", id).Delete(&entity.Resume{}).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "removing resume %s failed: %v", id, err)
		return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "deleting resume failed")
	}

	return nil
}

// GetUsableByUserId returns resumes matching can use: confirmed, active, with skills (confirmed ones, or ones read
// from the current file until the user confirms).
func (u resumeRepository) GetUsableByUserId(ctx context.Context, userId string, db *gorm.DB) ([]entity.Resume, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var resumes []entity.Resume

	err := tx.WithContext(ctx).
		Where("user_id = ? AND state = ? AND is_active = true", userId, resumestateenum.CONFIRMED).
		Where("cardinality(skills) > 0 OR EXISTS (SELECT 1 FROM resume_versions v WHERE v.id = resumes.current_version_id" +
			" AND v.deleted_at IS NULL AND cardinality(v.suggested_skills) > 0)").
		Order("is_default desc, created_at asc").Find(&resumes).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "getting usable resumes for user %s failed: %v", userId, err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting resumes failed")
	}

	return resumes, nil
}

func (u resumeRepository) LockById(ctx context.Context, userId string, id string, db *gorm.DB) (*entity.Resume, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var resume entity.Resume
	err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND user_id = ?", id, userId).First(&resume).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "locking resume %s failed: %v", id, err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "locking resume failed")
	}

	return &resume, nil
}
