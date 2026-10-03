package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

type ProfileRepository interface {
	Save(ctx context.Context, profile entity.Profile, db *gorm.DB) (entity.Profile, httperror.AppError)
	GetByUserId(ctx context.Context, userId string, db *gorm.DB) (*entity.Profile, httperror.AppError)
}

type profileRepository struct {
	DB *gorm.DB
}

func NewProfileRepository(db *gorm.DB) ProfileRepository {
	return &profileRepository{
		DB: db,
	}
}

func (u profileRepository) Save(ctx context.Context, profile entity.Profile, db *gorm.DB) (entity.Profile, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	if err := tx.WithContext(ctx).Save(&profile).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "saving profile for user %s failed: %v", profile.UserId, err)
		return entity.Profile{}, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "saving profile failed")
	}

	return profile, nil
}

func (u profileRepository) GetByUserId(ctx context.Context, userId string, db *gorm.DB) (*entity.Profile, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var profile entity.Profile

	if err := tx.WithContext(ctx).Where("user_id = ?", userId).First(&profile).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		logger.GetLogger().ErrorCtx(ctx, "getting profile for user %s failed: %v", userId, err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting profile failed")
	}

	return &profile, nil
}
