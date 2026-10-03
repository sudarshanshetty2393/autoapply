package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/invitestatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

type InviteRepository interface {
	Save(ctx context.Context, invite entity.Invite, db *gorm.DB) (entity.Invite, httperror.AppError)
	GetById(ctx context.Context, id string, db *gorm.DB) (*entity.Invite, httperror.AppError)
	GetByEmail(ctx context.Context, email string, db *gorm.DB) (*entity.Invite, httperror.AppError)
	GetAll(ctx context.Context, status *invitestatusenum.InviteStatus, db *gorm.DB) ([]entity.Invite, httperror.AppError)
}

type inviteRepository struct {
	DB *gorm.DB
}

func NewInviteRepository(db *gorm.DB) InviteRepository {
	return &inviteRepository{
		DB: db,
	}
}

func (u inviteRepository) Save(ctx context.Context, invite entity.Invite, db *gorm.DB) (entity.Invite, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	log := logger.GetLogger()

	if err := tx.WithContext(ctx).Save(&invite).Error; err != nil {
		log.ErrorCtx(ctx, "saving invite %s failed: %v", invite.ID, err)
		return entity.Invite{}, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "saving invite failed")
	}

	return invite, nil
}

func (u inviteRepository) GetById(ctx context.Context, id string, db *gorm.DB) (*entity.Invite, httperror.AppError) {
	return u.getOne(ctx, db, "id = ?", id)
}

func (u inviteRepository) GetByEmail(ctx context.Context, email string, db *gorm.DB) (*entity.Invite, httperror.AppError) {
	return u.getOne(ctx, db, "email = ?", email)
}

func (u inviteRepository) GetAll(
	ctx context.Context, status *invitestatusenum.InviteStatus, db *gorm.DB,
) ([]entity.Invite, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	log := logger.GetLogger()
	var invites []entity.Invite

	query := tx.WithContext(ctx).Order("created_at desc")
	if status != nil {
		query = query.Where("status = ?", *status)
	}

	if err := query.Find(&invites).Error; err != nil {
		log.ErrorCtx(ctx, "getting invites failed: %v", err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting invites failed")
	}

	return invites, nil
}

// getOne returns nil, nil when no row matches.
func (u inviteRepository) getOne(ctx context.Context, db *gorm.DB, query string, arg string) (*entity.Invite, httperror.AppError) {
	tx := u.DB
	if db != nil {
		tx = db
	}

	log := logger.GetLogger()
	var invite entity.Invite

	if err := tx.WithContext(ctx).Where(query, arg).First(&invite).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		log.ErrorCtx(ctx, "getting invite where %s failed: %v", query, err)
		return nil, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "getting invite failed")
	}

	return &invite, nil
}
