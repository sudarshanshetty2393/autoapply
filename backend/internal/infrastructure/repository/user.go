package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/roleenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/userstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

type UserRepository interface {
	Save(ctx context.Context, user entity.User, db *gorm.DB) (entity.User, httperror.AppError)
	GetById(ctx context.Context, id string, db *gorm.DB) (*entity.User, httperror.AppError)
	GetByEmail(ctx context.Context, email string, db *gorm.DB) (*entity.User, httperror.AppError)
	GetByGoogleSub(ctx context.Context, googleSub string, db *gorm.DB) (*entity.User, httperror.AppError)
	GetAll(ctx context.Context, db *gorm.DB) ([]entity.User, httperror.AppError)
	CountActiveAdmins(ctx context.Context, db *gorm.DB) (int64, httperror.AppError)
	LockById(ctx context.Context, id string, db *gorm.DB) httperror.AppError
}

type userRepository struct {
	DB *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{
		DB: db,
	}
}

func (u userRepository) Save(ctx context.Context, user entity.User, db *gorm.DB) (entity.User, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	log := logger.GetLogger()

	if err := tx.WithContext(ctx).Save(&user).Error; err != nil {
		log.ErrorCtx(ctx, "saving user %s failed: %v", user.ID, err)
		return entity.User{}, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "saving user failed")
	}

	return user, nil
}

func (u userRepository) GetById(ctx context.Context, id string, db *gorm.DB) (*entity.User, httperror.AppError) {
	return u.getOne(ctx, db, "id = ?", id)
}

func (u userRepository) GetByEmail(ctx context.Context, email string, db *gorm.DB) (*entity.User, httperror.AppError) {
	return u.getOne(ctx, db, "email = ?", email)
}

func (u userRepository) GetByGoogleSub(ctx context.Context, googleSub string, db *gorm.DB) (*entity.User, httperror.AppError) {
	return u.getOne(ctx, db, "google_sub = ?", googleSub)
}

func (u userRepository) GetAll(ctx context.Context, db *gorm.DB) ([]entity.User, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	log := logger.GetLogger()
	var users []entity.User

	if err := tx.WithContext(ctx).Order("created_at asc").Find(&users).Error; err != nil {
		log.ErrorCtx(ctx, "getting users failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting users failed")
	}

	return users, nil
}

func (u userRepository) CountActiveAdmins(ctx context.Context, db *gorm.DB) (int64, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	log := logger.GetLogger()
	var count int64

	err := tx.WithContext(ctx).Model(&entity.User{}).
		Where("role = ? AND status = ?", roleenum.ADMIN, userstatusenum.ACTIVE).
		Count(&count).Error
	if err != nil {
		log.ErrorCtx(ctx, "counting active admins failed: %v", err)
		return 0, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "counting admins failed")
	}

	return count, nil
}

// LockById takes a row lock on the user (SELECT ... FOR UPDATE) until the transaction
// ends, so per-user limits like "max 5 resumes" can't be raced by parallel requests.
func (u userRepository) LockById(ctx context.Context, id string, db *gorm.DB) httperror.AppError {
	tx := u.DB
	if db != nil {
		tx = db
	}

	var user entity.User

	if err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(&user).Error; err != nil {
		logger.GetLogger().ErrorCtx(ctx, "locking user %s failed: %v", id, err)
		return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "locking user failed")
	}

	return nil
}

// getOne returns nil, nil when no row matches.
func (u userRepository) getOne(ctx context.Context, db *gorm.DB, query string, arg string) (*entity.User, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	log := logger.GetLogger()
	var user entity.User

	if err := tx.WithContext(ctx).Where(query, arg).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		log.ErrorCtx(ctx, "getting user where %s failed: %v", query, err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting user failed")
	}

	return &user, nil
}
