package repository

import (
	"context"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

type HealthRepository interface {
	Ping(ctx context.Context, db *gorm.DB) httperror.AppError
}

type healthRepository struct {
	DB *gorm.DB
}

func NewHealthRepository(db *gorm.DB) HealthRepository {
	return &healthRepository{
		DB: db,
	}
}

func (u healthRepository) Ping(ctx context.Context, db *gorm.DB) httperror.AppError {
	tx := u.DB
	if db != nil {
		tx = db
	}

	log := logger.GetLogger()

	if err := tx.WithContext(ctx).Exec("SELECT 1").Error; err != nil {
		log.ErrorCtx(ctx, "pinging database failed: %v", err)
		return httperror.NewHTTPError(httperror.SERVICE_UNAVAILABLE, "database is unreachable")
	}

	return nil
}
