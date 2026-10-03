package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/controlstateenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

type UserControlsRepository interface {
	Save(ctx context.Context, controls entity.UserControls, db *gorm.DB) (entity.UserControls, httperror.AppError)
	GetByUserId(ctx context.Context, userId string, db *gorm.DB) (*entity.UserControls, httperror.AppError)
	GetAllRunning(ctx context.Context, db *gorm.DB) ([]entity.UserControls, httperror.AppError)
}

type userControlsRepository struct {
	DB *gorm.DB
}

func NewUserControlsRepository(db *gorm.DB) UserControlsRepository {
	return &userControlsRepository{
		DB: db,
	}
}

func (u userControlsRepository) Save(
	ctx context.Context, controls entity.UserControls, db *gorm.DB,
) (entity.UserControls, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	if err := tx.WithContext(ctx).Save(&controls).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "saving controls for user %s failed: %v", controls.UserId, err)
		return entity.UserControls{}, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "saving controls failed")
	}

	return controls, nil
}

func (u userControlsRepository) GetByUserId(ctx context.Context, userId string, db *gorm.DB) (*entity.UserControls, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var controls entity.UserControls

	if err := tx.WithContext(ctx).Where("user_id = ?", userId).First(&controls).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		logger.GetLogger().ErrorCtx(ctx, "getting controls for user %s failed: %v", userId, err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting controls failed")
	}

	return &controls, nil
}

// GetAllRunning lists controls in RUNNING or PAUSED state (a pause may have ended) for the apply scheduler.
func (u userControlsRepository) GetAllRunning(ctx context.Context, db *gorm.DB) ([]entity.UserControls, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var list []entity.UserControls

	err := tx.WithContext(ctx).Where("state IN ?", []controlstateenum.ControlState{controlstateenum.RUNNING, controlstateenum.PAUSED}).
		Order("user_id").Find(&list).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "getting running controls failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting controls failed")
	}

	return list, nil
}
