package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

type JDAnalysisRepository interface {
	Upsert(ctx context.Context, analysis entity.JDAnalysis, db *gorm.DB) httperror.AppError
	GetByHash(ctx context.Context, jdHash string, db *gorm.DB) (*entity.JDAnalysis, httperror.AppError)
	GetByHashes(ctx context.Context, jdHashes []string, withEmbedding bool, db *gorm.DB) (map[string]entity.JDAnalysis, httperror.AppError)
	DeleteUnused(ctx context.Context, db *gorm.DB) (int64, httperror.AppError)
}

type jdAnalysisRepository struct {
	DB *gorm.DB
}

func NewJDAnalysisRepository(db *gorm.DB) JDAnalysisRepository {
	return &jdAnalysisRepository{
		DB: db,
	}
}

// Upsert stores the analysis for a JD hash, replacing an older one (e.g. keyword → LLM).
func (u jdAnalysisRepository) Upsert(ctx context.Context, analysis entity.JDAnalysis, db *gorm.DB) httperror.AppError {
	tx := u.DB
	if db != nil {
		tx = db
	}

	err := tx.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:     []clause.Column{{Name: "jd_hash"}},
		TargetWhere: clause.Where{Exprs: []clause.Expression{clause.Expr{SQL: "deleted_at IS NULL"}}},
		DoUpdates: clause.AssignmentColumns([]string{
			"role_category", "must_have_skills", "nice_to_have_skills", "seniority",
			"domain", "experience_min_years", "experience_max_years", "embedding", "provider", "model", "updated_at",
		}),
	}).Create(&analysis).Error
	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "saving jd analysis failed: %v", err)
		return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "saving jd analysis failed")
	}

	return nil
}

func (u jdAnalysisRepository) GetByHash(ctx context.Context, jdHash string, db *gorm.DB) (*entity.JDAnalysis, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var analysis entity.JDAnalysis

	if err := tx.WithContext(ctx).Where("jd_hash = ?", jdHash).First(&analysis).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		logger.GetLogger().ErrorCtx(ctx, "getting jd analysis failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting jd analysis failed")
	}

	return &analysis, nil
}

// GetByHashes loads analyses keyed by JD hash; embeddings are large and loaded only when asked.
func (u jdAnalysisRepository) GetByHashes(
	ctx context.Context, jdHashes []string, withEmbedding bool, db *gorm.DB,
) (map[string]entity.JDAnalysis, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	result := map[string]entity.JDAnalysis{}
	if len(jdHashes) == 0 {
		return result, nil
	}

	query := tx.WithContext(ctx).Where("jd_hash IN ?", jdHashes)
	if !withEmbedding {
		query = query.Omit("embedding")
	}

	var analyses []entity.JDAnalysis
	if err := query.Find(&analyses).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "getting jd analyses failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting jd analyses failed")
	}

	for _, a := range analyses {
		result[a.JdHash] = a
	}

	return result, nil
}

// DeleteUnused removes job readings that no job (open or closed) has the description of any more.
func (u jdAnalysisRepository) DeleteUnused(ctx context.Context, db *gorm.DB) (int64, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	res := tx.WithContext(ctx).Exec(`DELETE FROM jd_analyses a WHERE NOT EXISTS (SELECT 1 FROM jobs j WHERE j.jd_hash = a.jd_hash)`)
	if res.Error != nil {
		logger.GetLogger().ErrorCtx(ctx, "deleting unused job readings failed: %v", res.Error)
		return 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "deleting job readings failed")
	}

	return res.RowsAffected, nil
}
