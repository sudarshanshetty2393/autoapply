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

type ExtensionTokenRepository interface {
	Save(ctx context.Context, token entity.ExtensionToken, db *gorm.DB) (entity.ExtensionToken, httperror.AppError)
	GetAllByUserId(ctx context.Context, userId string, db *gorm.DB) ([]entity.ExtensionToken, httperror.AppError)
	GetActiveByHash(ctx context.Context, tokenHash string, now time.Time, db *gorm.DB) (*entity.ExtensionToken, httperror.AppError)
	CountActive(ctx context.Context, userId string, now time.Time, db *gorm.DB) (int64, httperror.AppError)
	Delete(ctx context.Context, userId string, id string, db *gorm.DB) (bool, httperror.AppError)
	Touch(ctx context.Context, id string, now time.Time, db *gorm.DB) httperror.AppError
	PurgeEndedBefore(ctx context.Context, before time.Time, db *gorm.DB) (int64, httperror.AppError)
}

type extensionTokenRepository struct {
	DB *gorm.DB
}

func NewExtensionTokenRepository(db *gorm.DB) ExtensionTokenRepository {
	return &extensionTokenRepository{
		DB: db,
	}
}

func (u extensionTokenRepository) Save(
	ctx context.Context, token entity.ExtensionToken, db *gorm.DB,
) (entity.ExtensionToken, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	if err := tx.WithContext(ctx).Save(&token).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "saving extension token failed: %v", err)
		return entity.ExtensionToken{}, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "saving extension token failed")
	}

	return token, nil
}

func (u extensionTokenRepository) GetAllByUserId(
	ctx context.Context, userId string, db *gorm.DB,
) ([]entity.ExtensionToken, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var tokens []entity.ExtensionToken

	if err := tx.WithContext(ctx).Where("user_id = ?", userId).Order("created_at desc").Find(&tokens).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "listing extension tokens failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "listing extension tokens failed")
	}

	return tokens, nil
}

func (u extensionTokenRepository) GetActiveByHash(
	ctx context.Context, tokenHash string, now time.Time, db *gorm.DB,
) (*entity.ExtensionToken, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var token entity.ExtensionToken

	if err := tx.WithContext(ctx).Where("token_hash = ? AND expires_at > ?", tokenHash, now).First(&token).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		logger.GetLogger().ErrorCtx(ctx, "getting extension token failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "checking extension token failed")
	}

	return &token, nil
}

func (u extensionTokenRepository) CountActive(ctx context.Context, userId string, now time.Time, db *gorm.DB) (int64, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var count int64

	err := tx.WithContext(ctx).Model(&entity.ExtensionToken{}).Where("user_id = ? AND expires_at > ?", userId, now).Count(&count).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "counting extension tokens failed: %v", err)
		return 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "counting extension tokens failed")
	}

	return count, nil
}

// Delete revokes a token (soft delete); false if the user has no such token.
func (u extensionTokenRepository) Delete(ctx context.Context, userId string, id string, db *gorm.DB) (bool, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	result := tx.WithContext(ctx).Where("id = ? AND user_id = ?", id, userId).Delete(&entity.ExtensionToken{})
	if result.Error != nil {
		logger.GetLogger().ErrorCtx(ctx, "revoking extension token %s failed: %v", id, result.Error)
		return false, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "revoking extension token failed")
	}

	return result.RowsAffected == 1, nil
}

func (u extensionTokenRepository) Touch(ctx context.Context, id string, now time.Time, db *gorm.DB) httperror.AppError {
	tx := u.DB
	if db != nil {
		tx = db
	}

	if err := tx.WithContext(ctx).Model(&entity.ExtensionToken{}).Where("id = ?", id).Update("last_used_at", now).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "updating extension token %s failed: %v", id, err)
		return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "updating extension token failed")
	}

	return nil
}

// PurgeEndedBefore permanently removes tokens that expired or were revoked before the given time.
func (u extensionTokenRepository) PurgeEndedBefore(ctx context.Context, before time.Time, db *gorm.DB) (int64, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	result := tx.WithContext(ctx).Unscoped().Where("expires_at < ? OR deleted_at < ?", before, before).Delete(&entity.ExtensionToken{})
	if result.Error != nil {
		logger.GetLogger().ErrorCtx(ctx, "purging old extension tokens failed: %v", result.Error)
		return 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "purging extension tokens failed")
	}

	return result.RowsAffected, nil
}
