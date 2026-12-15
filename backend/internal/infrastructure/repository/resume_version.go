package repository

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/extractionstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/versionstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

type ResumeVersionRepository interface {
	Save(ctx context.Context, version entity.ResumeVersion, db *gorm.DB) (entity.ResumeVersion, httperror.AppError)
	GetById(ctx context.Context, id string, db *gorm.DB) (*entity.ResumeVersion, httperror.AppError)
	GetForResume(
		ctx context.Context, userId string, resumeId string, id string, db *gorm.DB,
	) (*entity.ResumeVersion, httperror.AppError)
	GetAllByResumeId(ctx context.Context, resumeId string, db *gorm.DB) ([]entity.ResumeVersion, httperror.AppError)
	GetByIds(ctx context.Context, ids []string, db *gorm.DB) ([]entity.ResumeVersion, httperror.AppError)
	MaxVersionNo(ctx context.Context, resumeId string, db *gorm.DB) (int, httperror.AppError)
	HardDelete(ctx context.Context, id string, db *gorm.DB) httperror.AppError
	// FinishRender stores a printed draft's file details and check, only while it is still the same pending draft;
	// false when it was replaced, deleted or confirmed meanwhile
	FinishRender(ctx context.Context, version entity.ResumeVersion, db *gorm.DB) (bool, httperror.AppError)
	GetUndescribed(ctx context.Context, limit int, maxAtsTries int, db *gorm.DB) ([]entity.ResumeVersion, httperror.AppError)
}

type resumeVersionRepository struct {
	DB *gorm.DB
}

func NewResumeVersionRepository(db *gorm.DB) ResumeVersionRepository {
	return &resumeVersionRepository{
		DB: db,
	}
}

func (u resumeVersionRepository) Save(
	ctx context.Context, version entity.ResumeVersion, db *gorm.DB,
) (entity.ResumeVersion, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	if err := tx.WithContext(ctx).Save(&version).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "saving resume version %s failed: %v", version.ID, err)
		return entity.ResumeVersion{}, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "saving resume version failed")
	}

	return version, nil
}

func (u resumeVersionRepository) GetById(ctx context.Context, id string, db *gorm.DB) (*entity.ResumeVersion, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var version entity.ResumeVersion

	if err := tx.WithContext(ctx).Where("id = ?", id).First(&version).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		logger.GetLogger().ErrorCtx(ctx, "getting resume version %s failed: %v", id, err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting resume version failed")
	}

	return &version, nil
}

// GetForResume returns a version only if it belongs to that resume and that user.
func (u resumeVersionRepository) GetForResume(
	ctx context.Context, userId string, resumeId string, id string, db *gorm.DB,
) (*entity.ResumeVersion, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var version entity.ResumeVersion

	err := tx.WithContext(ctx).Where("id = ? AND resume_id = ? AND user_id = ?", id, resumeId, userId).First(&version).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		logger.GetLogger().ErrorCtx(ctx, "getting resume version %s failed: %v", id, err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting resume version failed")
	}

	return &version, nil
}

// GetAllByResumeId lists versions newest first, without the (long) extracted text.
func (u resumeVersionRepository) GetAllByResumeId(
	ctx context.Context, resumeId string, db *gorm.DB,
) ([]entity.ResumeVersion, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var versions []entity.ResumeVersion

	err := tx.WithContext(ctx).Omit("extracted_text").Where("resume_id = ?", resumeId).Order("version_no desc").Find(&versions).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "getting versions of resume %s failed: %v", resumeId, err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting resume versions failed")
	}

	return versions, nil
}

func (u resumeVersionRepository) GetByIds(ctx context.Context, ids []string, db *gorm.DB) ([]entity.ResumeVersion, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var versions []entity.ResumeVersion
	if len(ids) == 0 {
		return versions, nil
	}

	if err := tx.WithContext(ctx).Omit("extracted_text").Where("id IN ?", ids).Find(&versions).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "getting resume versions failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting resume versions failed")
	}

	return versions, nil
}

func (u resumeVersionRepository) MaxVersionNo(ctx context.Context, resumeId string, db *gorm.DB) (int, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var maxNo *int

	err := tx.WithContext(ctx).Unscoped().Model(&entity.ResumeVersion{}).Where("resume_id = ?", resumeId).
		Select("MAX(version_no)").Scan(&maxNo).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "getting last version of resume %s failed: %v", resumeId, err)
		return 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting resume versions failed")
	}

	if maxNo == nil {
		return 0, nil
	}

	return *maxNo, nil
}

// HardDelete removes a draft version row (its file is deleted by the service). A version that was confirmed
// meanwhile is left alone.
func (u resumeVersionRepository) HardDelete(ctx context.Context, id string, db *gorm.DB) httperror.AppError {
	tx := u.DB
	if db != nil {
		tx = db
	}

	err := tx.WithContext(ctx).Unscoped().Where("id = ? AND status = ?", id, versionstatusenum.DRAFT).Delete(&entity.ResumeVersion{}).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "removing resume version %s failed: %v", id, err)
		return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "removing resume version failed")
	}

	return nil
}

// GetUndescribed returns current versions of confirmed resumes whose text was read but not yet described by the AI
// or not yet split into sections for the ATS check (until that has failed maxAtsTries times).
func (u resumeVersionRepository) GetUndescribed(
	ctx context.Context, limit int, maxAtsTries int, db *gorm.DB,
) ([]entity.ResumeVersion, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var versions []entity.ResumeVersion

	err := tx.WithContext(ctx).
		Joins("JOIN resumes r ON r.current_version_id = resume_versions.id AND r.deleted_at IS NULL").
		Where("resume_versions.extraction_status = ? AND (resume_versions.focus_at IS NULL OR "+
			"(resume_versions.structured IS NULL AND resume_versions.ats_attempts < ?))", extractionstatusenum.DONE, maxAtsTries).
		Order("resume_versions.updated_at").Limit(limit).Find(&versions).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "getting resumes to describe failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting resumes failed")
	}

	return versions, nil
}

func (u resumeVersionRepository) FinishRender(ctx context.Context, v entity.ResumeVersion, db *gorm.DB) (bool, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	res := tx.WithContext(ctx).Model(&entity.ResumeVersion{}).
		Where("id = ? AND status = ? AND extraction_status = ?", v.ID, versionstatusenum.DRAFT, extractionstatusenum.PENDING).
		Updates(map[string]any{
			"size_bytes": v.SizeBytes, "sha256": v.Sha256, "extracted_text": v.ExtractedText, "extracted_at": v.ExtractedAt,
			"extraction_status": v.ExtractionStatus, "extraction_error": v.ExtractionError, "ats": v.Ats, "ats_score": v.AtsScore,
			"updated_at": time.Now(),
		})
	if res.Error != nil {
		logger.GetLogger().ErrorCtx(ctx, "saving printed resume version %s failed: %v", v.ID, res.Error)
		return false, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "saving resume version failed")
	}

	return res.RowsAffected == 1, nil
}
