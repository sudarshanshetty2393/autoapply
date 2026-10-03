package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

type CompanyFilter struct {
	Query       string
	ATS         string
	CompanyType string
	Limit       int
	Offset      int
}

type CompanyRepository interface {
	Save(ctx context.Context, company entity.Company, db *gorm.DB) (entity.Company, httperror.AppError)
	GetById(ctx context.Context, id string, db *gorm.DB) (*entity.Company, httperror.AppError)
	GetByIds(ctx context.Context, ids []string, db *gorm.DB) ([]entity.Company, httperror.AppError)
	GetByBoard(ctx context.Context, ats atsenum.ATS, boardToken string, db *gorm.DB) (*entity.Company, httperror.AppError)
	GetByCareersURL(ctx context.Context, careersURL string, db *gorm.DB) (*entity.Company, httperror.AppError)
	SlugExists(ctx context.Context, slug string, db *gorm.DB) (bool, httperror.AppError)
	List(ctx context.Context, filter CompanyFilter, db *gorm.DB) ([]entity.Company, int64, httperror.AppError)
	GetDueForCrawl(ctx context.Context, checkedBefore time.Time, limit int, db *gorm.DB) ([]entity.Company, httperror.AppError)
}

type companyRepository struct {
	DB *gorm.DB
}

func NewCompanyRepository(db *gorm.DB) CompanyRepository {
	return &companyRepository{
		DB: db,
	}
}

func (u companyRepository) Save(ctx context.Context, company entity.Company, db *gorm.DB) (entity.Company, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	if err := tx.WithContext(ctx).Save(&company).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "saving company %s failed: %v", company.Name, err)
		return entity.Company{}, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "saving company failed")
	}

	return company, nil
}

func (u companyRepository) GetById(ctx context.Context, id string, db *gorm.DB) (*entity.Company, httperror.AppError) {
	return u.getOne(ctx, db, "id = ?", id)
}

func (u companyRepository) GetByIds(ctx context.Context, ids []string, db *gorm.DB) ([]entity.Company, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var companies []entity.Company
	if len(ids) == 0 {
		return companies, nil
	}

	if err := tx.WithContext(ctx).Where("id IN ?", ids).Find(&companies).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "getting companies failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting companies failed")
	}

	return companies, nil
}

func (u companyRepository) GetByBoard(
	ctx context.Context, ats atsenum.ATS, boardToken string, db *gorm.DB,
) (*entity.Company, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var company entity.Company

	err := tx.WithContext(ctx).Where("ats = ? AND lower(board_token) = ?", ats, strings.ToLower(boardToken)).First(&company).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		logger.GetLogger().ErrorCtx(ctx, "getting company by board failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting company failed")
	}

	return &company, nil
}

func (u companyRepository) GetByCareersURL(ctx context.Context, careersURL string, db *gorm.DB) (*entity.Company, httperror.AppError) {
	return u.getOne(ctx, db, "lower(careers_url) = ?", strings.ToLower(careersURL))
}

func (u companyRepository) SlugExists(ctx context.Context, slug string, db *gorm.DB) (bool, httperror.AppError) {
	company, err := u.getOne(ctx, db, "slug = ?", slug)
	return company != nil, err
}

// List searches the shared directory by name, ATS and type, ordered by name.
func (u companyRepository) List(ctx context.Context, filter CompanyFilter, db *gorm.DB) ([]entity.Company, int64, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	query := tx.WithContext(ctx).Model(&entity.Company{})
	if filter.Query != "" {
		query = query.Where("name ILIKE ?", "%"+filter.Query+"%")
	}
	if filter.ATS != "" {
		query = query.Where("ats = ?", strings.ToUpper(filter.ATS))
	}
	if filter.CompanyType != "" {
		query = query.Where("company_type = ?", strings.ToUpper(filter.CompanyType))
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "counting companies failed: %v", err)
		return nil, 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "listing companies failed")
	}

	var companies []entity.Company
	if err := query.Order("name asc").Limit(filter.Limit).Offset(filter.Offset).Find(&companies).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "listing companies failed: %v", err)
		return nil, 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "listing companies failed")
	}

	return companies, total, nil
}

// GetDueForCrawl returns active, crawlable companies not checked since checkedBefore (never-checked first).
func (u companyRepository) GetDueForCrawl(
	ctx context.Context, checkedBefore time.Time, limit int, db *gorm.DB,
) ([]entity.Company, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var companies []entity.Company

	err := tx.WithContext(ctx).
		Where("is_active = true AND ats IN ? AND (last_checked_at IS NULL OR last_checked_at < ?)", atsenum.Crawlable, checkedBefore).
		Order("last_checked_at asc nulls first").Limit(limit).Find(&companies).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "getting companies due for crawl failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting companies failed")
	}

	return companies, nil
}

func (u companyRepository) getOne(ctx context.Context, db *gorm.DB, query string, arg string) (*entity.Company, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var company entity.Company

	if err := tx.WithContext(ctx).Where(query, arg).First(&company).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		logger.GetLogger().ErrorCtx(ctx, "getting company where %s failed: %v", query, err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting company failed")
	}

	return &company, nil
}
