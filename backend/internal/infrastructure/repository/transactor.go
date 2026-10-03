package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

var errRollback = errors.New("rollback")

// Transactor runs several repository calls in one database transaction.
// Pass the tx it gives you as the db argument of each repository method.
type Transactor interface {
	WithTransaction(ctx context.Context, fn func(tx *gorm.DB) httperror.AppError) httperror.AppError
}

type transactor struct {
	DB *gorm.DB
}

func NewTransactor(db *gorm.DB) Transactor {
	return &transactor{
		DB: db,
	}
}

// WithTransaction commits when fn returns nil and rolls back when it returns an error.
func (t transactor) WithTransaction(ctx context.Context, fn func(tx *gorm.DB) httperror.AppError) httperror.AppError {
	var appErr httperror.AppError

	err := t.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		appErr = fn(tx)
		if appErr != nil {
			return errRollback
		}
		return nil
	})

	if appErr != nil {
		return appErr
	}

	if err != nil {
		logger.GetLogger().ErrorCtx(ctx, "transaction failed: %v", err)
		return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "transaction failed")
	}

	return nil
}
