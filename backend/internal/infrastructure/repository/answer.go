package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

type AnswerRepository interface {
	Save(ctx context.Context, answer entity.Answer, db *gorm.DB) (entity.Answer, httperror.AppError)
	CreateMany(ctx context.Context, answers []entity.Answer, db *gorm.DB) httperror.AppError
	GetAllByUserId(ctx context.Context, userId string, db *gorm.DB) ([]entity.Answer, httperror.AppError)
	GetByKey(ctx context.Context, userId string, key string, db *gorm.DB) (*entity.Answer, httperror.AppError)
	DeleteByKey(ctx context.Context, userId string, key string, db *gorm.DB) (bool, httperror.AppError)
	CountByUserId(ctx context.Context, userId string, db *gorm.DB) (int64, httperror.AppError)
}

type answerRepository struct {
	DB *gorm.DB
}

func NewAnswerRepository(db *gorm.DB) AnswerRepository {
	return &answerRepository{
		DB: db,
	}
}

func (u answerRepository) Save(ctx context.Context, answer entity.Answer, db *gorm.DB) (entity.Answer, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	if err := tx.WithContext(ctx).Save(&answer).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "saving answer %s failed: %v", answer.Key, err)
		return entity.Answer{}, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "saving answer failed")
	}

	return answer, nil
}

func (u answerRepository) CreateMany(ctx context.Context, answers []entity.Answer, db *gorm.DB) httperror.AppError {
	tx := u.DB
	if db != nil {
		tx = db
	}

	if len(answers) == 0 {
		return nil
	}

	if err := tx.WithContext(ctx).Create(&answers).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "creating %d answers failed: %v", len(answers), err)
		return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "creating answers failed")
	}

	return nil
}

func (u answerRepository) GetAllByUserId(ctx context.Context, userId string, db *gorm.DB) ([]entity.Answer, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var answers []entity.Answer

	if err := tx.WithContext(ctx).Where("user_id = ?", userId).Order("key asc").Find(&answers).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "getting answers for user %s failed: %v", userId, err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting answers failed")
	}

	return answers, nil
}

func (u answerRepository) GetByKey(ctx context.Context, userId string, key string, db *gorm.DB) (*entity.Answer, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var answer entity.Answer

	if err := tx.WithContext(ctx).Where("user_id = ? AND key = ?", userId, key).First(&answer).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		logger.GetLogger().ErrorCtx(ctx, "getting answer %s failed: %v", key, err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting answer failed")
	}

	return &answer, nil
}

// DeleteByKey removes the answer for good (it is plain user content) and reports whether it existed.
func (u answerRepository) DeleteByKey(ctx context.Context, userId string, key string, db *gorm.DB) (bool, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	result := tx.WithContext(ctx).Unscoped().Where("user_id = ? AND key = ?", userId, key).Delete(&entity.Answer{})
	if result.Error != nil {
		logger.GetLogger().ErrorCtx(ctx, "deleting answer %s failed: %v", key, result.Error)
		return false, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "deleting answer failed")
	}

	return result.RowsAffected > 0, nil
}

func (u answerRepository) CountByUserId(ctx context.Context, userId string, db *gorm.DB) (int64, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var count int64

	if err := tx.WithContext(ctx).Model(&entity.Answer{}).Where("user_id = ?", userId).Count(&count).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "counting answers failed: %v", err)
		return 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "counting answers failed")
	}

	return count, nil
}
