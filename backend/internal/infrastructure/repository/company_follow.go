package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

// CompanyFollowRepository keeps the companies a user follows.
type CompanyFollowRepository interface {
	Set(ctx context.Context, userId string, companyId string, follow bool, db *gorm.DB) httperror.AppError
	Ids(ctx context.Context, userId string, db *gorm.DB) ([]string, httperror.AppError)
	// ToAlert lists the alert settings of users who follow a company, want its new jobs sent and have a chat linked
	ToAlert(ctx context.Context, db *gorm.DB) ([]entity.NotificationSettings, httperror.AppError)
	// Checked notes up to when a user's followed companies were looked through
	Checked(ctx context.Context, userId string, at time.Time, db *gorm.DB) httperror.AppError
}

type companyFollowRepository struct {
	DB *gorm.DB
}

func NewCompanyFollowRepository(db *gorm.DB) CompanyFollowRepository {
	return &companyFollowRepository{DB: db}
}

func (u companyFollowRepository) Set(ctx context.Context, userId string, companyId string, follow bool, db *gorm.DB) httperror.AppError {
	sql := `INSERT INTO company_follows (user_id, company_id, created_at) SELECT ?, id, clock_timestamp() FROM companies WHERE id = ?
		ON CONFLICT DO NOTHING`
	if !follow {
		sql = `DELETE FROM company_follows WHERE user_id = ? AND company_id = ?`
	}

	return u.check(ctx, "following a company", u.tx(db).WithContext(ctx).Exec(sql, userId, companyId).Error)
}

func (u companyFollowRepository) Ids(ctx context.Context, userId string, db *gorm.DB) ([]string, httperror.AppError) {
	ids := []string{}
	err := u.tx(db).WithContext(ctx).Raw(`SELECT company_id FROM company_follows WHERE user_id = ? ORDER BY created_at DESC`, userId).
		Scan(&ids).Error

	return ids, u.check(ctx, "reading followed companies", err)
}

func (u companyFollowRepository) ToAlert(ctx context.Context, db *gorm.DB) ([]entity.NotificationSettings, httperror.AppError) {
	var list []entity.NotificationSettings
	err := u.tx(db).WithContext(ctx).Where("on_followed AND telegram_chat_id IS NOT NULL").
		Where("user_id IN (SELECT id FROM users WHERE status = 'ACTIVE' AND deleted_at IS NULL)").
		Where("EXISTS (SELECT 1 FROM company_follows f WHERE f.user_id = notification_settings.user_id)").Find(&list).Error

	return list, u.check(ctx, "reading who to alert", err)
}

func (u companyFollowRepository) Checked(ctx context.Context, userId string, at time.Time, db *gorm.DB) httperror.AppError {
	err := u.tx(db).WithContext(ctx).Exec(`UPDATE notification_settings SET followed_checked_at = ? WHERE user_id = ?`, at, userId).Error

	return u.check(ctx, "noting the check", err)
}

func (u companyFollowRepository) check(ctx context.Context, doing string, err error) httperror.AppError {
	if err == nil {
		return nil
	}
	logger.GetLogger().ErrorCtx(ctx, "%s failed: %v", doing, err)

	return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, doing+" failed")
}

func (u companyFollowRepository) tx(db *gorm.DB) *gorm.DB {
	if db != nil {
		return db
	}

	return u.DB
}
