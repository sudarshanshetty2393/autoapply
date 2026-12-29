package payment

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

const (
	MsgNoCoupon     = "This coupon doesn't exist."
	MsgCouponOff    = "This coupon isn't active any more."
	MsgCouponUsedUp = "This coupon has been fully used."
	MsgCouponHeld   = "Others are paying with the last uses of this coupon right now. Try again in half an hour."
	MsgCouponOpen   = "Your last payment with this coupon isn't finished. Wait for its result, or try again in half an hour."
	MsgCouponCode   = "Use 3 to 20 letters and digits, without spaces."
	MsgCouponTaken  = "There is already a coupon with this name."
	MsgCouponLocked = "People have used this coupon, so its name and percent can't change. Make a new one instead."
	MsgCouponCount  = "It was used %d times already, so the count can't be lower."
)

// CouponRequest makes or changes a coupon.
type CouponRequest struct {
	Code       string `json:"code" validate:"required,max=20"`
	PercentOff int    `json:"percentOff" validate:"required,gte=1,lte=99"`
	MaxUses    int    `json:"maxUses" validate:"required,gte=1,lte=100000"`
	Active     bool   `json:"active"`
}

type CouponResponse struct {
	Id         string    `json:"id"`
	Code       string    `json:"code"`
	PercentOff int       `json:"percentOff"`
	MaxUses    int       `json:"maxUses"`
	Active     bool      `json:"active"`
	Used       int       `json:"used"` // paid
	Held       int       `json:"held"` // paying now
	CreatedAt  time.Time `json:"createdAt"`
}

// QuoteRequest asks what something costs with a coupon.
type QuoteRequest struct {
	Product string `json:"product" validate:"required,oneof=PRO PRO_PLUS PACK"`
	Coupon  string `json:"coupon" validate:"required,max=40"`
}

type QuoteResponse struct {
	Coupon     string `json:"coupon"`
	PercentOff int    `json:"percentOff"`
	FullInr    int    `json:"fullInr"`
	AmountInr  int    `json:"amountInr"`
}

var couponCode = regexp.MustCompile(`^[A-Z0-9]{3,20}$`)

func codeOf(raw string) string { return strings.ToUpper(strings.TrimSpace(raw)) }

// discounted is a price after a percentage off, in whole rupees rounded up.
func discounted(amount int, percentOff int) int {
	const all = 100
	return max(1, (amount*(all-percentOff)+all-1)/all)
}

// refusal is why a coupon can't be used now, "" when it can.
func refusal(c *repository.CouponRow) string {
	switch {
	case c == nil:
		return MsgNoCoupon
	case !c.Active:
		return MsgCouponOff
	case c.Used >= c.MaxUses:
		return MsgCouponUsedUp
	case c.Used+c.Held >= c.MaxUses:
		return MsgCouponHeld
	}

	return ""
}

func conflict(message string) httperror.AppError {
	return httperror.NewHTTPError(httperror.CONFLICT, message)
}

// coupon is one the user can use now. What they hold themselves doesn't count against them: it is let go when they pay.
func (s *paymentService) coupon(ctx context.Context, userId string, raw string) (*repository.CouponRow, httperror.AppError) {
	c, err := s.repo.CouponRepository.ByCode(ctx, codeOf(raw), userId, nil)
	if err != nil {
		return nil, err
	}
	if why := refusal(c); why != "" {
		return nil, conflict(why)
	}

	return c, nil
}

func (s *paymentService) Quote(ctx context.Context, userId string, req QuoteRequest) (QuoteResponse, httperror.AppError) {
	st, err := s.standing(ctx, userId)
	if err != nil {
		return QuoteResponse{}, err
	}
	if !s.canBuy(st.Role) {
		return QuoteResponse{}, httperror.NewHTTPError(httperror.SERVICE_UNAVAILABLE, MsgOff)
	}
	c, err := s.coupon(ctx, userId, req.Coupon)
	if err != nil {
		return QuoteResponse{}, err
	}
	full := s.offerOf(*st, req.Product).AmountInr

	return QuoteResponse{Coupon: c.Code, PercentOff: c.PercentOff, FullInr: full, AmountInr: discounted(full, c.PercentOff)}, nil
}

// letGo ends the user's own unfinished payments with a coupon, so an abandoned try doesn't keep a use from them. The
// orders are closed at the provider first: one that could still be paid keeps its place.
func (s *paymentService) letGo(ctx context.Context, userId string, couponId string) httperror.AppError {
	open, err := s.repo.CouponRepository.HeldBy(ctx, couponId, userId, nil)
	if err != nil {
		return err
	}
	for _, p := range open {
		if p.Test == s.provider.Live() { // made with the other keys; it runs out by itself
			continue
		}
		if endErr := s.provider.EndOrder(ctx, p.ID); endErr != nil {
			logger.GetLogger().WarnCtx(ctx, "closing the order of payment %s failed: %v", p.ID, endErr)
		}
		if _, _, settleErr := s.settle(ctx, p); settleErr != nil {
			logger.GetLogger().WarnCtx(ctx, "settling payment %s failed: %v", p.ID, settleErr)
		}
	}
	open, err = s.repo.CouponRepository.HeldBy(ctx, couponId, userId, nil)
	if err == nil && len(open) > 0 {
		err = conflict(MsgCouponOpen)
	}

	return err
}

// hold stores a payment; with a coupon only while the coupon has a use left, however many people press Pay at once.
func (s *paymentService) hold(ctx context.Context, p *entity.Payment) httperror.AppError {
	if p.CouponId == nil {
		return s.repo.PaymentRepository.Save(ctx, p, nil)
	}

	return s.repo.Transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
		c, err := s.repo.CouponRepository.LockById(ctx, *p.CouponId, tx)
		if err != nil {
			return err
		}
		if why := refusal(c); why != "" {
			return conflict(why)
		}
		return s.repo.PaymentRepository.Save(ctx, p, tx)
	})
}

func (s *paymentService) Coupons(ctx context.Context) ([]CouponResponse, httperror.AppError) {
	rows, err := s.repo.CouponRepository.All(ctx, nil)
	if err != nil {
		return nil, err
	}
	out := make([]CouponResponse, 0, len(rows))
	for _, c := range rows {
		out = append(out, couponResponse(c))
	}

	return out, nil
}

// SaveCoupon makes a coupon (id "") or changes one.
func (s *paymentService) SaveCoupon(
	ctx context.Context, adminId string, id string, req CouponRequest,
) (CouponResponse, httperror.AppError) {
	code, now := codeOf(req.Code), s.now()
	if !couponCode.MatchString(code) {
		return CouponResponse{}, httperror.NewHTTPError(httperror.BAD_REQUEST, MsgCouponCode)
	}
	row := repository.CouponRow{Coupon: entity.Coupon{ID: entity.NewID(), CreatedBy: adminId, CreatedAt: now}}
	err := s.repo.Transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
		if id != "" {
			c, err := s.repo.CouponRepository.LockById(ctx, id, tx)
			if err != nil {
				return err
			}
			if c == nil {
				return httperror.NewHTTPError(httperror.NOT_FOUND, MsgNoCoupon)
			}
			row = *c
			if row.Used+row.Held > 0 && (row.Code != code || row.PercentOff != req.PercentOff) {
				return conflict(MsgCouponLocked)
			}
			if req.MaxUses < row.Used {
				return conflict(fmt.Sprintf(MsgCouponCount, row.Used))
			}
		}
		same, err := s.repo.CouponRepository.ByCode(ctx, code, "", tx)
		if err != nil {
			return err
		}
		if same != nil && same.ID != row.ID {
			return conflict(MsgCouponTaken)
		}
		row.Code, row.PercentOff, row.MaxUses, row.Active, row.UpdatedAt = code, req.PercentOff, req.MaxUses, req.Active, now
		return s.repo.CouponRepository.Save(ctx, &row.Coupon, tx)
	})
	if err != nil {
		return CouponResponse{}, err
	}
	logger.GetLogger().InfoCtx(ctx, "admin %s saved coupon %s: %d%% off, %d uses, active %t",
		adminId, code, req.PercentOff, req.MaxUses, req.Active)

	return couponResponse(row), nil
}

func couponResponse(c repository.CouponRow) CouponResponse {
	return CouponResponse{
		Id: c.ID, Code: c.Code, PercentOff: c.PercentOff, MaxUses: c.MaxUses, Active: c.Active,
		Used: c.Used, Held: c.Held, CreatedAt: c.CreatedAt,
	}
}
