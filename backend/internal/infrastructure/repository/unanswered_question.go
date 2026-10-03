package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/questionstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

type UnansweredQuestionRepository interface {
	Save(ctx context.Context, question entity.UnansweredQuestion, db *gorm.DB) (entity.UnansweredQuestion, httperror.AppError)
	GetById(ctx context.Context, userId string, id string, db *gorm.DB) (*entity.UnansweredQuestion, httperror.AppError)
	GetByKey(ctx context.Context, userId string, key string, db *gorm.DB) (*entity.UnansweredQuestion, httperror.AppError)
	GetByIds(ctx context.Context, userId string, ids []string, db *gorm.DB) ([]entity.UnansweredQuestion, httperror.AppError)
	List(ctx context.Context, userId string, status questionstatusenum.QuestionStatus, limit int, db *gorm.DB) (
		[]entity.UnansweredQuestion, httperror.AppError)
}

type unansweredQuestionRepository struct {
	DB *gorm.DB
}

func NewUnansweredQuestionRepository(db *gorm.DB) UnansweredQuestionRepository {
	return &unansweredQuestionRepository{
		DB: db,
	}
}

func (u unansweredQuestionRepository) Save(
	ctx context.Context, question entity.UnansweredQuestion, db *gorm.DB,
) (entity.UnansweredQuestion, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	if err := tx.WithContext(ctx).Save(&question).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "saving question %s failed: %v", question.ID, err)
		return entity.UnansweredQuestion{}, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "saving question failed")
	}

	return question, nil
}

func (u unansweredQuestionRepository) GetById(
	ctx context.Context, userId string, id string, db *gorm.DB,
) (*entity.UnansweredQuestion, httperror.AppError) {
	return u.getOne(ctx, db, "id = ? AND user_id = ?", id, userId)
}

func (u unansweredQuestionRepository) GetByKey(
	ctx context.Context, userId string, key string, db *gorm.DB,
) (*entity.UnansweredQuestion, httperror.AppError) {
	return u.getOne(ctx, db, "user_id = ? AND question_key = ?", userId, key)
}

func (u unansweredQuestionRepository) GetByIds(
	ctx context.Context, userId string, ids []string, db *gorm.DB,
) ([]entity.UnansweredQuestion, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var questions []entity.UnansweredQuestion
	if len(ids) == 0 {
		return questions, nil
	}

	if err := tx.WithContext(ctx).Where("user_id = ? AND id IN ?", userId, ids).Find(&questions).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "getting questions failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting questions failed")
	}

	return questions, nil
}

// List returns the most frequent questions first.
func (u unansweredQuestionRepository) List(
	ctx context.Context, userId string, status questionstatusenum.QuestionStatus, limit int, db *gorm.DB,
) ([]entity.UnansweredQuestion, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	query := tx.WithContext(ctx).Where("user_id = ?", userId)
	if status != "" {
		query = query.Where("status = ?", status)
	}

	var questions []entity.UnansweredQuestion
	if err := query.Order("occurrences desc, updated_at desc").Limit(limit).Find(&questions).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "listing questions failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "listing questions failed")
	}

	return questions, nil
}

func (u unansweredQuestionRepository) getOne(
	ctx context.Context, db *gorm.DB, query string, args ...interface{},
) (*entity.UnansweredQuestion, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var question entity.UnansweredQuestion

	if err := tx.WithContext(ctx).Where(query, args...).First(&question).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		logger.GetLogger().ErrorCtx(ctx, "getting question failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting question failed")
	}

	return &question, nil
}
