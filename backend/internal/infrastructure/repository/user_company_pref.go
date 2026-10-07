package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

type UserCompanyPrefRepository interface {
	Get(ctx context.Context, userId string, companyId string, db *gorm.DB) (*entity.UserCompanyPref, httperror.AppError)
	GetForCompanies(ctx context.Context, userId string, companyIds []string, db *gorm.DB) ([]entity.UserCompanyPref, httperror.AppError)
	Save(ctx context.Context, pref entity.UserCompanyPref, db *gorm.DB) (entity.UserCompanyPref, httperror.AppError)
	Delete(ctx context.Context, userId string, companyId string, db *gorm.DB) httperror.AppError
}

type userCompanyPrefRepository struct {
	DB *gorm.DB
}

func NewUserCompanyPrefRepository(db *gorm.DB) UserCompanyPrefRepository {
	return &userCompanyPrefRepository{
		DB: db,
	}
}

func (u userCompanyPrefRepository) Get(
	ctx context.Context, userId string, companyId string, db *gorm.DB,
) (*entity.UserCompanyPref, httperror.AppError) {
	var pref entity.UserCompanyPref

	err := u.tx(db).WithContext(ctx).Where("user_id = ? AND company_id = ?", userId, companyId).First(&pref).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		logger.GetLogger().ErrorCtx(ctx, "getting company preference failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting company preference failed")
	}

	return &pref, nil
}

func (u userCompanyPrefRepository) GetForCompanies(
	ctx context.Context, userId string, companyIds []string, db *gorm.DB,
) ([]entity.UserCompanyPref, httperror.AppError) {
	prefs := []entity.UserCompanyPref{}
	if len(companyIds) == 0 {
		return prefs, nil
	}

	if err := u.tx(db).WithContext(ctx).Where("user_id = ? AND company_id IN ?", userId, companyIds).Find(&prefs).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "getting company preferences failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting company preferences failed")
	}

	return prefs, nil
}

func (u userCompanyPrefRepository) Save(
	ctx context.Context, pref entity.UserCompanyPref, db *gorm.DB,
) (entity.UserCompanyPref, httperror.AppError) {
	if err := u.tx(db).WithContext(ctx).Save(&pref).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "saving company preference failed: %v", err)
		return entity.UserCompanyPref{}, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "saving company preference failed")
	}

	return pref, nil
}

func (u userCompanyPrefRepository) Delete(ctx context.Context, userId string, companyId string, db *gorm.DB) httperror.AppError {
	err := u.tx(db).WithContext(ctx).Where("user_id = ? AND company_id = ?", userId, companyId).Delete(&entity.UserCompanyPref{}).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "deleting company preference failed: %v", err)
		return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "deleting company preference failed")
	}

	return nil
}

func (u userCompanyPrefRepository) tx(db *gorm.DB) *gorm.DB {
	if db != nil {
		return db
	}

	return u.DB
}
