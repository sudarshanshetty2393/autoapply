package repository

import (
	"context"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

type ApplicationEventRepository interface {
	Save(ctx context.Context, event entity.ApplicationEvent, db *gorm.DB) (entity.ApplicationEvent, httperror.AppError)
	GetAllByApplicationId(
		ctx context.Context, userId string, applicationId string, db *gorm.DB,
	) ([]entity.ApplicationEvent, httperror.AppError)
}

type applicationEventRepository struct {
	DB *gorm.DB
}

func NewApplicationEventRepository(db *gorm.DB) ApplicationEventRepository {
	return &applicationEventRepository{
		DB: db,
	}
}

func (u applicationEventRepository) Save(
	ctx context.Context, event entity.ApplicationEvent, db *gorm.DB,
) (entity.ApplicationEvent, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	if err := tx.WithContext(ctx).Save(&event).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "saving application event failed: %v", err)
		return entity.ApplicationEvent{}, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "saving application event failed")
	}

	return event, nil
}

// GetAllByApplicationId returns the status timeline, oldest first.
func (u applicationEventRepository) GetAllByApplicationId(
	ctx context.Context, userId string, applicationId string, db *gorm.DB,
) ([]entity.ApplicationEvent, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var events []entity.ApplicationEvent

	err := tx.WithContext(ctx).Where("user_id = ? AND application_id = ?", userId, applicationId).Order("created_at asc").Find(&events).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "getting events of application %s failed: %v", applicationId, err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting application events failed")
	}

	return events, nil
}
