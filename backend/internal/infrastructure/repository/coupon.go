package repository

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/paymentstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
)

// CouponRow is a coupon with the payments made with it.
type CouponRow struct {
	entity.Coupon
	Used int // paid, also when refunded later
	Held int // sent to pay, not over yet
}

type CouponRepository interface {
	Save(ctx context.Context, c *entity.Coupon, db *gorm.DB) httperror.AppError
	All(ctx context.Context, db *gorm.DB) ([]CouponRow, httperror.AppError)
	// ByCode is nil when there is none. Held leaves out what butUser holds
	ByCode(ctx context.Context, code string, butUser string, db *gorm.DB) (*CouponRow, httperror.AppError)
	// LockById keeps others from using or changing the coupon until the transaction ends
	LockById(ctx context.Context, id string, tx *gorm.DB) (*CouponRow, httperror.AppError)
	// HeldBy are a user's payments with the coupon that are still open
	HeldBy(ctx context.Context, id string, userId string, db *gorm.DB) ([]entity.Payment, httperror.AppError)
}

type couponRepository struct {
	DB *gorm.DB
}

func NewCouponRepository(db *gorm.DB) CouponRepository {
	return &couponRepository{DB: db}
}

func (u couponRepository) tx(ctx context.Context, db *gorm.DB) *gorm.DB {
	if db != nil {
		return db.WithContext(ctx)
	}

	return u.DB.WithContext(ctx)
}

func (u couponRepository) Save(ctx context.Context, c *entity.Coupon, db *gorm.DB) httperror.AppError {
	return failure(ctx, "saving the coupon", u.tx(ctx, db).Save(c).Error)
}

const (
	couponRows = `SELECT c.*,
		(SELECT count(*) FROM payments p WHERE p.coupon_id = c.id AND p.paid_at IS NOT NULL) AS used,
		(SELECT count(*) FROM payments p WHERE p.coupon_id = c.id AND p.status = 'CREATED' AND p.user_id IS DISTINCT FROM ?) AS held
		FROM coupons c `
	nobody = ""
)

func (u couponRepository) All(ctx context.Context, db *gorm.DB) ([]CouponRow, httperror.AppError) {
	var rows []CouponRow
	err := u.tx(ctx, db).Raw(couponRows+"ORDER BY c.created_at DESC", nobody).Scan(&rows).Error

	return rows, failure(ctx, "reading the coupons", err)
}

func (u couponRepository) one(ctx context.Context, db *gorm.DB, where string, args ...any) (*CouponRow, httperror.AppError) {
	var rows []CouponRow
	if err := u.tx(ctx, db).Raw(couponRows+where, args...).Scan(&rows).Error; err != nil || len(rows) == 0 {
		return nil, failure(ctx, "reading the coupon", err)
	}

	return &rows[0], nil
}

func (u couponRepository) ByCode(ctx context.Context, code string, butUser string, db *gorm.DB) (*CouponRow, httperror.AppError) {
	return u.one(ctx, db, "WHERE c.code = ?", butUser, code)
}

func (u couponRepository) LockById(ctx context.Context, id string, tx *gorm.DB) (*CouponRow, httperror.AppError) {
	// locked first, then counted: the counts must see what others did while this waited
	var c []entity.Coupon
	if err := u.tx(ctx, tx).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).Find(&c).Error; err != nil {
		return nil, failure(ctx, "locking the coupon", err)
	}

	return u.one(ctx, tx, "WHERE c.id = ?", nobody, id)
}

func (u couponRepository) HeldBy(ctx context.Context, id string, userId string, db *gorm.DB) ([]entity.Payment, httperror.AppError) {
	var rows []entity.Payment
	err := u.tx(ctx, db).Where("coupon_id = ? AND user_id = ? AND status = ?", id, userId, paymentstatusenum.CREATED).Find(&rows).Error

	return rows, failure(ctx, "reading the payments", err)
}
