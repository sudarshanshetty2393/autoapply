package repository

import (
	"context"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

type SkillYearRepository interface {
	GetAllByUserId(ctx context.Context, userId string, db *gorm.DB) ([]entity.SkillYear, httperror.AppError)
	ReplaceAll(ctx context.Context, userId string, items []entity.SkillYear, db *gorm.DB) httperror.AppError
}

type skillYearRepository struct {
	DB *gorm.DB
}

func NewSkillYearRepository(db *gorm.DB) SkillYearRepository {
	return &skillYearRepository{
		DB: db,
	}
}

func (u skillYearRepository) GetAllByUserId(ctx context.Context, userId string, db *gorm.DB) ([]entity.SkillYear, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var items []entity.SkillYear

	if err := tx.WithContext(ctx).Where("user_id = ?", userId).Order("years desc, skill asc").Find(&items).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "getting skill years for user %s failed: %v", userId, err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting skill years failed")
	}

	return items, nil
}

// ReplaceAll deletes the user's rows and inserts items; call it inside a transaction.
func (u skillYearRepository) ReplaceAll(ctx context.Context, userId string, items []entity.SkillYear, db *gorm.DB) httperror.AppError {
	tx := u.DB
	if db != nil {
		tx = db
	}

	log := logger.GetLogger()

	if err := tx.WithContext(ctx).Unscoped().Where("user_id = ?", userId).Delete(&entity.SkillYear{}).Error; err != nil {
		log.ErrorCtx(ctx, "clearing skill years for user %s failed: %v", userId, err)
		return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "saving skill years failed")
	}

	if len(items) == 0 {
		return nil
	}

	if err := tx.WithContext(ctx).Create(&items).Error; err != nil {
		log.ErrorCtx(ctx, "inserting skill years for user %s failed: %v", userId, err)
		return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "saving skill years failed")
	}

	return nil
}
