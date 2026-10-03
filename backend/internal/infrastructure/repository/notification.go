package repository

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

type NotificationSettingsRepository interface {
	Save(ctx context.Context, settings entity.NotificationSettings, db *gorm.DB) (entity.NotificationSettings, httperror.AppError)
	GetByUserId(ctx context.Context, userId string, db *gorm.DB) (*entity.NotificationSettings, httperror.AppError)
	GetByLinkCodeHash(ctx context.Context, codeHash string, db *gorm.DB) (*entity.NotificationSettings, httperror.AppError)
	GetByChatId(ctx context.Context, chatId int64, db *gorm.DB) (*entity.NotificationSettings, httperror.AppError)
	GetAllWithDailySummary(ctx context.Context, db *gorm.DB) ([]entity.NotificationSettings, httperror.AppError)
	ClearExpiredLinkCodes(ctx context.Context, now time.Time, db *gorm.DB) (int64, httperror.AppError)
}

type notificationSettingsRepository struct {
	DB *gorm.DB
}

func NewNotificationSettingsRepository(db *gorm.DB) NotificationSettingsRepository {
	return &notificationSettingsRepository{
		DB: db,
	}
}

func (u notificationSettingsRepository) Save(
	ctx context.Context, settings entity.NotificationSettings, db *gorm.DB,
) (entity.NotificationSettings, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	if err := tx.WithContext(ctx).Save(&settings).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "saving notification settings of user %s failed: %v", settings.UserId, err)
		return entity.NotificationSettings{}, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "saving notification settings failed")
	}

	return settings, nil
}

func (u notificationSettingsRepository) GetByUserId(
	ctx context.Context, userId string, db *gorm.DB,
) (*entity.NotificationSettings, httperror.AppError) {
	return u.getOne(ctx, db, "user_id = ?", userId)
}

func (u notificationSettingsRepository) GetByLinkCodeHash(
	ctx context.Context, codeHash string, db *gorm.DB,
) (*entity.NotificationSettings, httperror.AppError) {
	return u.getOne(ctx, db, "link_code_hash = ?", codeHash)
}

func (u notificationSettingsRepository) GetByChatId(
	ctx context.Context, chatId int64, db *gorm.DB,
) (*entity.NotificationSettings, httperror.AppError) {
	return u.getOne(ctx, db, "telegram_chat_id = ?", chatId)
}

// GetAllWithDailySummary returns linked users who want the daily summary (active users only).
func (u notificationSettingsRepository) GetAllWithDailySummary(
	ctx context.Context, db *gorm.DB,
) ([]entity.NotificationSettings, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var settings []entity.NotificationSettings

	err := tx.WithContext(ctx).
		Where("daily_summary AND telegram_chat_id IS NOT NULL").
		Where("user_id IN (SELECT id FROM users WHERE status = 'ACTIVE' AND deleted_at IS NULL)").
		Find(&settings).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "getting daily summary users failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting notification settings failed")
	}

	return settings, nil
}

func (u notificationSettingsRepository) getOne(
	ctx context.Context, db *gorm.DB, query string, args ...interface{},
) (*entity.NotificationSettings, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var settings entity.NotificationSettings

	if err := tx.WithContext(ctx).Where(query, args...).First(&settings).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		logger.GetLogger().ErrorCtx(ctx, "getting notification settings failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting notification settings failed")
	}

	return &settings, nil
}

type NotificationRepository interface {
	Save(ctx context.Context, notification entity.Notification, db *gorm.DB) (entity.Notification, httperror.AppError)
	GetById(ctx context.Context, id string, db *gorm.DB) (*entity.Notification, httperror.AppError)
	DeleteCreatedBefore(ctx context.Context, before time.Time, db *gorm.DB) (int64, httperror.AppError)
}

type notificationRepository struct {
	DB *gorm.DB
}

func NewNotificationRepository(db *gorm.DB) NotificationRepository {
	return &notificationRepository{
		DB: db,
	}
}

func (u notificationRepository) Save(
	ctx context.Context, notification entity.Notification, db *gorm.DB,
) (entity.Notification, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	if err := tx.WithContext(ctx).Save(&notification).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "saving notification failed: %v", err)
		return entity.Notification{}, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "saving notification failed")
	}

	return notification, nil
}

func (u notificationRepository) GetById(ctx context.Context, id string, db *gorm.DB) (*entity.Notification, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var notification entity.Notification

	if err := tx.WithContext(ctx).Where("id = ?", id).First(&notification).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		logger.GetLogger().ErrorCtx(ctx, "getting notification %s failed: %v", id, err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting notification failed")
	}

	return &notification, nil
}

func (u notificationRepository) DeleteCreatedBefore(ctx context.Context, before time.Time, db *gorm.DB) (int64, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	result := tx.WithContext(ctx).Unscoped().Where("created_at < ?", before).Delete(&entity.Notification{})
	if result.Error != nil {
		logger.GetLogger().ErrorCtx(ctx, "deleting old notifications failed: %v", result.Error)
		return 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "deleting old notifications failed")
	}

	return result.RowsAffected, nil
}

func (u notificationSettingsRepository) ClearExpiredLinkCodes(ctx context.Context, now time.Time, db *gorm.DB) (int64, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	result := tx.WithContext(ctx).Model(&entity.NotificationSettings{}).Where("link_code_expires_at < ?", now).
		Updates(map[string]interface{}{"link_code_hash": nil, "link_code_expires_at": nil})
	if result.Error != nil {
		logger.GetLogger().ErrorCtx(ctx, "clearing expired link codes failed: %v", result.Error)
		return 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "clearing link codes failed")
	}

	return result.RowsAffected, nil
}
