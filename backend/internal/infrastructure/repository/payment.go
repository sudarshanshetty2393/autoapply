package repository

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/paymentstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

// PaymentRow is a payment with its user's email, for admins.
type PaymentRow struct {
	entity.Payment
	Email *string
}

type PaymentRepository interface {
	Save(ctx context.Context, p *entity.Payment, db *gorm.DB) httperror.AppError
	// Get is any payment; nil when there is none
	Get(ctx context.Context, id string, db *gorm.DB) (*entity.Payment, httperror.AppError)
	// Lock reads a payment and keeps others from changing it until the transaction ends
	Lock(ctx context.Context, id string, tx *gorm.DB) (*entity.Payment, httperror.AppError)
	// Mine are a user's payments that money moved for, newest first
	Mine(ctx context.Context, userId string, db *gorm.DB) ([]entity.Payment, httperror.AppError)
	// Newest are everyone's, for admins
	Newest(ctx context.Context, limit int, db *gorm.DB) ([]PaymentRow, httperror.AppError)
	// Unsettled are payments not known to be paid, refunded or over, made before a time
	Unsettled(ctx context.Context, before time.Time, limit int, db *gorm.DB) ([]entity.Payment, httperror.AppError)
	// CountSince is how often a user started to pay since a time
	CountSince(ctx context.Context, userId string, since time.Time, db *gorm.DB) (int64, httperror.AppError)
}

type paymentRepository struct {
	DB *gorm.DB
}

func NewPaymentRepository(db *gorm.DB) PaymentRepository {
	return &paymentRepository{DB: db}
}

func (u paymentRepository) tx(ctx context.Context, db *gorm.DB) *gorm.DB {
	if db != nil {
		return db.WithContext(ctx)
	}

	return u.DB.WithContext(ctx)
}

// failure logs what went wrong in the database and answers a plain 500; nil stays nil.
func failure(ctx context.Context, what string, err error) httperror.AppError {
	if err == nil {
		return nil
	}
	logger.GetLogger().ErrorCtx(ctx, "%s failed: %v", what, err)

	return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, what+" failed")
}

func (u paymentRepository) Save(ctx context.Context, p *entity.Payment, db *gorm.DB) httperror.AppError {
	return failure(ctx, "saving the payment", u.tx(ctx, db).Save(p).Error)
}

func (u paymentRepository) one(ctx context.Context, q *gorm.DB) (*entity.Payment, httperror.AppError) {
	var rows []entity.Payment
	if err := q.Limit(1).Find(&rows).Error; err != nil || len(rows) == 0 {
		return nil, failure(ctx, "reading the payment", err)
	}

	return &rows[0], nil
}

func (u paymentRepository) Get(ctx context.Context, id string, db *gorm.DB) (*entity.Payment, httperror.AppError) {
	return u.one(ctx, u.tx(ctx, db).Where("id = ?", id))
}

func (u paymentRepository) Lock(ctx context.Context, id string, tx *gorm.DB) (*entity.Payment, httperror.AppError) {
	return u.one(ctx, u.tx(ctx, tx).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id))
}

func (u paymentRepository) Mine(ctx context.Context, userId string, db *gorm.DB) ([]entity.Payment, httperror.AppError) {
	var rows []entity.Payment
	err := u.tx(ctx, db).Where("user_id = ? AND paid_at IS NOT NULL", userId).Order("paid_at DESC").Find(&rows).Error

	return rows, failure(ctx, "reading the payments", err)
}

func (u paymentRepository) Newest(ctx context.Context, limit int, db *gorm.DB) ([]PaymentRow, httperror.AppError) {
	var rows []PaymentRow
	err := u.tx(ctx, db).Table("payments p").Select("p.*, u.email").Joins("LEFT JOIN users u ON u.id = p.user_id").
		Where("p.status <> ?", paymentstatusenum.EXPIRED).Order("p.created_at DESC").Limit(limit).Scan(&rows).Error

	return rows, failure(ctx, "reading the payments", err)
}

func (u paymentRepository) Unsettled(
	ctx context.Context, before time.Time, limit int, db *gorm.DB,
) ([]entity.Payment, httperror.AppError) {
	var rows []entity.Payment
	err := u.tx(ctx, db).Where("status IN ? AND created_at < ?",
		[]paymentstatusenum.PaymentStatus{paymentstatusenum.CREATED, paymentstatusenum.REFUND_PENDING}, before).
		Order("updated_at").Limit(limit).Find(&rows).Error

	return rows, failure(ctx, "reading open payments", err)
}

func (u paymentRepository) CountSince(ctx context.Context, userId string, since time.Time, db *gorm.DB) (int64, httperror.AppError) {
	var n int64
	err := u.tx(ctx, db).Model(&entity.Payment{}).Where("user_id = ? AND created_at >= ?", userId, since).Count(&n).Error

	return n, failure(ctx, "counting payments", err)
}
