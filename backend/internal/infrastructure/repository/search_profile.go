package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

type SearchProfileRepository interface {
	Save(ctx context.Context, profile entity.SearchProfile, db *gorm.DB) (entity.SearchProfile, httperror.AppError)
	GetById(ctx context.Context, userId string, id string, db *gorm.DB) (*entity.SearchProfile, httperror.AppError)
	GetAllByUserId(ctx context.Context, userId string, db *gorm.DB) ([]entity.SearchProfile, httperror.AppError)
	GetAllEnabled(ctx context.Context, db *gorm.DB) ([]entity.SearchProfile, httperror.AppError)
	CountByUserId(ctx context.Context, userId string, db *gorm.DB) (int64, httperror.AppError)
	Delete(ctx context.Context, id string, db *gorm.DB) httperror.AppError
}

type searchProfileRepository struct {
	DB *gorm.DB
}

func NewSearchProfileRepository(db *gorm.DB) SearchProfileRepository {
	return &searchProfileRepository{
		DB: db,
	}
}

func (u searchProfileRepository) Save(
	ctx context.Context, profile entity.SearchProfile, db *gorm.DB,
) (entity.SearchProfile, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	if err := tx.WithContext(ctx).Save(&profile).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "saving search profile %s failed: %v", profile.ID, err)
		return entity.SearchProfile{}, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "saving search profile failed")
	}

	return profile, nil
}

func (u searchProfileRepository) GetById(
	ctx context.Context, userId string, id string, db *gorm.DB,
) (*entity.SearchProfile, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var profile entity.SearchProfile

	if err := tx.WithContext(ctx).Where("id = ? AND user_id = ?", id, userId).First(&profile).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		logger.GetLogger().ErrorCtx(ctx, "getting search profile %s failed: %v", id, err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting search profile failed")
	}

	return &profile, nil
}

func (u searchProfileRepository) GetAllByUserId(
	ctx context.Context, userId string, db *gorm.DB,
) ([]entity.SearchProfile, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var profiles []entity.SearchProfile

	if err := tx.WithContext(ctx).Where("user_id = ?", userId).Order("created_at asc").Find(&profiles).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "getting search profiles for user %s failed: %v", userId, err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting search profiles failed")
	}

	return profiles, nil
}

// GetAllEnabled returns every enabled search profile of active users (used by matching).
func (u searchProfileRepository) GetAllEnabled(ctx context.Context, db *gorm.DB) ([]entity.SearchProfile, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var profiles []entity.SearchProfile

	err := tx.WithContext(ctx).
		Joins("JOIN users ON users.id = search_profiles.user_id AND users.status = 'ACTIVE' AND users.deleted_at IS NULL").
		Where("search_profiles.is_enabled = true").Order("search_profiles.user_id, search_profiles.created_at").
		Find(&profiles).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "getting enabled search profiles failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting search profiles failed")
	}

	return profiles, nil
}

func (u searchProfileRepository) CountByUserId(ctx context.Context, userId string, db *gorm.DB) (int64, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var count int64

	if err := tx.WithContext(ctx).Model(&entity.SearchProfile{}).Where("user_id = ?", userId).Count(&count).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "counting search profiles failed: %v", err)
		return 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "counting search profiles failed")
	}

	return count, nil
}

func (u searchProfileRepository) Delete(ctx context.Context, id string, db *gorm.DB) httperror.AppError {
	tx := u.DB
	if db != nil {
		tx = db
	}

	if err := tx.WithContext(ctx).Where("id = ?", id).Delete(&entity.SearchProfile{}).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "deleting search profile %s failed: %v", id, err)
		return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "deleting search profile failed")
	}

	return nil
}
