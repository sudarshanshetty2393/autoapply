package repository

import (
	"context"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

type SalaryBandRepository interface {
	Upsert(ctx context.Context, band entity.SalaryBand, db *gorm.DB) httperror.AppError
	GetForCompanies(ctx context.Context, companyIds []string, userId string, db *gorm.DB) ([]entity.SalaryBand, httperror.AppError)
}

type salaryBandRepository struct {
	DB *gorm.DB
}

func NewSalaryBandRepository(db *gorm.DB) SalaryBandRepository {
	return &salaryBandRepository{
		DB: db,
	}
}

// Upsert saves a band; a user's band and the shared band for the same company and
// level are separate rows (the unique index is on company, level and user).
func (u salaryBandRepository) Upsert(ctx context.Context, band entity.SalaryBand, db *gorm.DB) httperror.AppError {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var existing entity.SalaryBand

	query := tx.WithContext(ctx).Where("company_id = ? AND level = ?", band.CompanyId, band.Level)
	if band.UserId == nil {
		query = query.Where("user_id IS NULL")
	} else {
		query = query.Where("user_id = ?", *band.UserId)
	}

	err := query.Limit(1).Find(&existing).Error
	if err == nil && existing.ID != "" {
		band.ID, band.CreatedAt = existing.ID, existing.CreatedAt
	}

	if err == nil {
		err = tx.WithContext(ctx).Save(&band).Error
	}

	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "saving salary band failed: %v", err)
		return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "saving salary band failed")
	}

	return nil
}

// GetForCompanies returns shared bands plus the user's own bands for those companies.
func (u salaryBandRepository) GetForCompanies(
	ctx context.Context, companyIds []string, userId string, db *gorm.DB,
) ([]entity.SalaryBand, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var bands []entity.SalaryBand

	query := tx.WithContext(ctx).Where("user_id IS NULL OR user_id = ?", userId).Order("company_id, level")
	if companyIds != nil {
		query = query.Where("company_id IN ?", companyIds)
	}

	if err := query.Find(&bands).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "getting salary bands failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting salary bands failed")
	}

	return bands, nil
}
