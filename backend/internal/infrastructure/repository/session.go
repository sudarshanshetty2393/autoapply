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

type SessionRepository interface {
	Save(ctx context.Context, session entity.Session, db *gorm.DB) (entity.Session, httperror.AppError)
	GetActiveByTokenHash(ctx context.Context, tokenHash string, now time.Time, db *gorm.DB) (*entity.Session, httperror.AppError)
	UpdateLastSeen(ctx context.Context, id string, now time.Time, db *gorm.DB) httperror.AppError
	Revoke(ctx context.Context, id string, now time.Time, db *gorm.DB) httperror.AppError
	RevokeAllByUserId(ctx context.Context, userId string, now time.Time, db *gorm.DB) httperror.AppError
	DeleteEndedBefore(ctx context.Context, before time.Time, db *gorm.DB) (int64, httperror.AppError)
}

type sessionRepository struct {
	DB *gorm.DB
}

func NewSessionRepository(db *gorm.DB) SessionRepository {
	return &sessionRepository{
		DB: db,
	}
}

func (u sessionRepository) Save(ctx context.Context, session entity.Session, db *gorm.DB) (entity.Session, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	log := logger.GetLogger()

	if err := tx.WithContext(ctx).Omit("User").Save(&session).Error; err != nil {
		log.ErrorCtx(ctx, "saving session for user %s failed: %v", session.UserId, err)
		return entity.Session{}, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "saving session failed")
	}

	return session, nil
}

// GetActiveByTokenHash returns the unexpired, unrevoked session with its user in one query, or nil, nil.
func (u sessionRepository) GetActiveByTokenHash(
	ctx context.Context, tokenHash string, now time.Time, db *gorm.DB,
) (*entity.Session, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	log := logger.GetLogger()
	var session entity.Session

	err := tx.WithContext(ctx).Joins("User").
		Where("sessions.token_hash = ? AND sessions.revoked_at IS NULL AND sessions.expires_at > ?", tokenHash, now).
		First(&session).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		log.ErrorCtx(ctx, "getting session by token hash failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting session failed")
	}

	return &session, nil
}

func (u sessionRepository) UpdateLastSeen(ctx context.Context, id string, now time.Time, db *gorm.DB) httperror.AppError {
	return u.update(ctx, db, "updating last seen", map[string]interface{}{"last_seen_at": now}, "id = ?", id)
}

func (u sessionRepository) Revoke(ctx context.Context, id string, now time.Time, db *gorm.DB) httperror.AppError {
	return u.update(ctx, db, "revoking session", map[string]interface{}{"revoked_at": now},
		"id = ? AND revoked_at IS NULL", id)
}

func (u sessionRepository) RevokeAllByUserId(ctx context.Context, userId string, now time.Time, db *gorm.DB) httperror.AppError {
	return u.update(ctx, db, "revoking user sessions", map[string]interface{}{"revoked_at": now},
		"user_id = ? AND revoked_at IS NULL", userId)
}

func (u sessionRepository) update(
	ctx context.Context, db *gorm.DB, action string, values map[string]interface{}, query string, arg string,
) httperror.AppError {
	tx := u.DB
	if db != nil {
		tx = db
	}

	log := logger.GetLogger()

	if err := tx.WithContext(ctx).Model(&entity.Session{}).Where(query, arg).Updates(values).Error; err != nil {
		log.ErrorCtx(ctx, "%s failed: %v", action, err)
		return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, action+" failed")
	}

	return nil
}

// DeleteEndedBefore removes sessions that expired or were revoked before the given time.
func (u sessionRepository) DeleteEndedBefore(ctx context.Context, before time.Time, db *gorm.DB) (int64, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	result := tx.WithContext(ctx).Unscoped().Where("expires_at < ? OR revoked_at < ?", before, before).Delete(&entity.Session{})
	if result.Error != nil {
		logger.GetLogger().ErrorCtx(ctx, "deleting old sessions failed: %v", result.Error)
		return 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "deleting old sessions failed")
	}

	return result.RowsAffected, nil
}
