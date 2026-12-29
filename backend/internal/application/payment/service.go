// Package payment sells plans and credit packs through Cashfree. A purchase gives something only after Cashfree itself
// says the order is paid: the browser coming back and the webhook only say when to ask.
package payment

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/plan"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/paymentstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/planenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/productenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/roleenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/cashfree"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

type PaymentService interface {
	Offers(ctx context.Context, userId string) (OffersResponse, httperror.AppError)
	Start(ctx context.Context, userId string, req StartRequest) (StartResponse, httperror.AppError)
	// Check asks the provider whether the user's payment went through, and gives what was bought
	Check(ctx context.Context, userId string, id string) (CheckResponse, httperror.AppError)
	// Quote is a price with a coupon
	Quote(ctx context.Context, userId string, req QuoteRequest) (QuoteResponse, httperror.AppError)
	Mine(ctx context.Context, userId string) ([]PaymentResponse, httperror.AppError)
	// Webhook is the provider saying that something happened to an order
	Webhook(ctx context.Context, timestamp string, signature string, body []byte) httperror.AppError

	All(ctx context.Context) ([]AdminPaymentResponse, httperror.AppError)
	Coupons(ctx context.Context) ([]CouponResponse, httperror.AppError)
	SaveCoupon(ctx context.Context, adminId string, id string, req CouponRequest) (CouponResponse, httperror.AppError)
	Refund(ctx context.Context, adminId string, id string) (PaymentResponse, httperror.AppError)

	// Settle asks for the results that never came (periodic), and tells users whose plan ends soon
	Settle(ctx context.Context) httperror.AppError
}

// Alerts tells a user something about their plan.
type Alerts interface {
	PlanNote(ctx context.Context, userId string, text string, tx *gorm.DB) httperror.AppError
}

type paymentService struct {
	repo     repository.Repository
	plans    plan.Buyer
	provider cashfree.Client
	alerts   Alerts
	settings Settings
	now      func() time.Time
}

func NewPaymentService(
	repo repository.Repository, plans plan.Buyer, provider cashfree.Client, alerts Alerts, settings Settings,
) PaymentService {
	return &paymentService{repo: repo, plans: plans, provider: provider, alerts: alerts, settings: settings, now: time.Now}
}

var mobile = regexp.MustCompile(`^[6-9]\d{9}$`)

// phoneOf is the 10 digits of an Indian mobile number, "" when it isn't one.
func phoneOf(raw string) string {
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, raw)
	for _, prefix := range []string{"91", "0"} {
		if rest, found := strings.CutPrefix(digits, prefix); found && mobile.MatchString(rest) {
			return rest
		}
	}
	if mobile.MatchString(digits) {
		return digits
	}

	return ""
}

// canBuy: selling is on and, with test keys (which cost nothing), the user is an admin or the server a local one.
func (s *paymentService) canBuy(role roleenum.Role) bool {
	return s.settings.Enabled && s.provider.Configured() &&
		(s.provider.Live() || s.settings.TestForAll || role == roleenum.ADMIN)
}

func (s *paymentService) date(t time.Time) string {
	return t.In(s.settings.Location).Format(dateFormat)
}

func (s *paymentService) offers(st repository.PlanStanding) []Offer {
	now := s.now()
	has := st.Plan != nil && now.Before(*st.EndsAt) && *st.Plan != planenum.FREE
	length := time.Duration(s.settings.PlanDays) * 24 * time.Hour //nolint:mnd // a day
	out := []Offer{}

	for _, p := range []productenum.Product{productenum.PRO, productenum.PRO_PLUS} {
		o := Offer{Product: p, Kind: productenum.NEW, AmountInr: s.settings.Prices[p], Days: s.settings.PlanDays}
		ends := now.Add(length)
		if has {
			left := st.EndsAt.Sub(now)
			switch {
			case planenum.Plan(p) == *st.Plan:
				o.Kind, ends = productenum.RENEW, st.EndsAt.Add(length)
				if left+length > s.settings.MaxAhead {
					o.Refused = fmt.Sprintf(MsgPaidAhead, s.date(*st.EndsAt))
				}
			case p == productenum.PRO:
				o.Refused, ends = fmt.Sprintf(MsgHasBigger, s.date(*st.EndsAt)), *st.EndsAt
			default: // the difference in price for the time left, in whole rupees
				o.Kind, ends = productenum.UPGRADE, *st.EndsAt
				more := s.settings.Prices[productenum.PRO_PLUS] - s.settings.Prices[productenum.PRO]
				o.AmountInr = max(1, int((int64(more)*int64(left)+int64(length)-1)/int64(length)))
				o.Days = int((left + 24*time.Hour - 1) / (24 * time.Hour)) //nolint:mnd // whole days, rounded up
			}
		}
		o.EndsAt = &ends
		out = append(out, o)
	}
	pack := Offer{Product: productenum.PACK, Kind: productenum.CREDITS, AmountInr: s.settings.Prices[productenum.PACK]}
	if has {
		pack.EndsAt = st.EndsAt
	} else {
		pack.Refused = MsgNeedsPlan
	}

	return append(out, pack)
}

func (s *paymentService) offerOf(st repository.PlanStanding, product string) Offer {
	offers := s.offers(st)

	return offers[slices.IndexFunc(offers, func(o Offer) bool { return string(o.Product) == product })]
}

func (s *paymentService) standing(ctx context.Context, userId string) (*repository.PlanStanding, httperror.AppError) {
	st, err := s.repo.PlanRepository.Standing(ctx, userId, nil)
	if err == nil && st == nil {
		err = httperror.NewHTTPError(httperror.NOT_FOUND, plan.MsgUserNotFound)
	}

	return st, err
}

func (s *paymentService) Offers(ctx context.Context, userId string) (OffersResponse, httperror.AppError) {
	st, err := s.standing(ctx, userId)
	if err != nil {
		return OffersResponse{}, err
	}
	resp := OffersResponse{Enabled: s.canBuy(st.Role), Test: !s.provider.Live(), Offers: s.offers(*st)}
	resp.PackTailoring, resp.PackReferrals = s.settings.pack()

	return resp, nil
}

func (s *paymentService) Start(ctx context.Context, userId string, req StartRequest) (StartResponse, httperror.AppError) {
	st, err := s.standing(ctx, userId)
	if err != nil {
		return StartResponse{}, err
	}
	if !s.canBuy(st.Role) {
		return StartResponse{}, httperror.NewHTTPError(httperror.SERVICE_UNAVAILABLE, MsgOff)
	}
	phone := phoneOf(req.Phone)
	if phone == "" {
		return StartResponse{}, httperror.NewHTTPError(httperror.BAD_REQUEST, MsgBadPhone)
	}
	o := s.offerOf(*st, req.Product)
	if o.Refused != "" {
		return StartResponse{}, httperror.NewHTTPError(httperror.CONFLICT, o.Refused)
	}
	now := s.now()
	p := entity.Payment{
		ID: entity.NewID(), UserId: &userId, Product: o.Product, Kind: o.Kind, AmountInr: o.AmountInr, FullInr: o.AmountInr, Days: o.Days,
		Status: paymentstatusenum.CREATED, Test: !s.provider.Live(), CreatedAt: now, UpdatedAt: now,
	}
	if strings.TrimSpace(req.Coupon) != "" {
		c, err := s.coupon(ctx, userId, req.Coupon)
		if err != nil {
			return StartResponse{}, err
		}
		p.CouponId, p.CouponCode, p.AmountInr = &c.ID, c.Code, discounted(o.AmountInr, c.PercentOff)
	}
	// an upgrade gets cheaper by the hour: the user never pays more than what they saw
	if req.AmountInr < p.AmountInr {
		return StartResponse{}, httperror.NewHTTPError(httperror.CONFLICT, fmt.Sprintf(MsgNewPrice, p.AmountInr))
	}
	n, err := s.repo.PaymentRepository.CountSince(ctx, userId, now.Add(-time.Hour), nil)
	if err != nil {
		return StartResponse{}, err
	}
	if n >= int64(s.settings.MaxPerHour) {
		return StartResponse{}, httperror.NewHTTPError(httperror.TOO_MANY_REQUESTS, MsgTooMany)
	}
	user, err := s.repo.UserRepository.GetById(ctx, userId, nil)
	if err != nil {
		return StartResponse{}, err
	}
	if user == nil {
		return StartResponse{}, httperror.NewHTTPError(httperror.NOT_FOUND, plan.MsgUserNotFound)
	}

	// stored before the order exists, so an order that is paid always has its payment here
	if p.CouponId != nil {
		if err := s.letGo(ctx, userId, *p.CouponId); err != nil {
			return StartResponse{}, err
		}
	}
	if err := s.hold(ctx, &p); err != nil {
		return StartResponse{}, err
	}
	order := cashfree.NewOrder{
		Id: p.ID, AmountInr: p.AmountInr, CustomerId: userId, Email: user.Email, Phone: phone,
		Note: "JobStride " + strings.ReplaceAll(o.Product.Label(), "+", " Plus"), ExpiresAt: now.Add(s.settings.OrderTime),
		ReturnURL: s.settings.WebBaseURL + "/plans?payment=" + p.ID,
	}
	if strings.HasPrefix(s.settings.WebBaseURL, "https://") {
		order.NotifyURL = s.settings.WebBaseURL + "/api/v1/payments/webhook"
	}
	made, callErr := s.provider.CreateOrder(ctx, order)
	if callErr != nil {
		logger.GetLogger().ErrorCtx(ctx, "creating the order of payment %s failed: %v", p.ID, callErr)
		// nobody was given the page to pay it on
		p.Status = paymentstatusenum.EXPIRED
		_ = s.repo.PaymentRepository.Save(ctx, &p, nil)
		return StartResponse{}, httperror.NewHTTPError(httperror.SERVICE_UNAVAILABLE, MsgBusy)
	}
	logger.GetLogger().InfoCtx(ctx, "payment %s started: %s %s for ₹%d", p.ID, p.Kind, p.Product, p.AmountInr)

	return StartResponse{Id: p.ID, SessionId: made.SessionId, Mode: s.provider.Mode()}, nil
}

func (s *paymentService) Check(ctx context.Context, userId string, id string) (CheckResponse, httperror.AppError) {
	p, err := s.repo.PaymentRepository.Get(ctx, id, nil)
	if err != nil {
		return CheckResponse{}, err
	}
	if p == nil || p.UserId == nil || *p.UserId != userId {
		return CheckResponse{}, httperror.NewHTTPError(httperror.NOT_FOUND, MsgNotFound)
	}
	p, state, callErr := s.settle(ctx, *p)
	if callErr != nil {
		logger.GetLogger().WarnCtx(ctx, "checking payment %s failed: %v", id, callErr)
		return CheckResponse{}, httperror.NewHTTPError(httperror.SERVICE_UNAVAILABLE, MsgCheckLater)
	}

	return CheckResponse{State: state, Payment: response(*p)}, nil
}

// settle brings a payment up to date with the provider. Safe to run any number of times, also at the same moment: the
// row is locked while something is given, and given once.
func (s *paymentService) settle(ctx context.Context, p entity.Payment) (*entity.Payment, string, error) {
	switch p.Status {
	case paymentstatusenum.REFUND_PENDING:
		done, err := s.settleRefund(ctx, p)
		return done, StatePaid, err
	case paymentstatusenum.PAID, paymentstatusenum.REFUNDED:
		return &p, StatePaid, nil
	case paymentstatusenum.CREATED, paymentstatusenum.EXPIRED:
	}
	order, err := s.provider.Order(ctx, p.ID)
	switch {
	case errors.Is(err, cashfree.ErrNotFound): // the order was never made
		order.Status = cashfree.OrderExpired
	case err != nil:
		return nil, "", err
	}
	if order.Status == cashfree.OrderPaid {
		done, err := s.paid(ctx, p, order)
		return done, StatePaid, err
	}
	if order.Status == cashfree.OrderExpired || order.Status == cashfree.OrderTerminated {
		done, err := s.change(ctx, p.ID, func(row *entity.Payment, _ *gorm.DB) httperror.AppError {
			if row.Status == paymentstatusenum.CREATED {
				row.Status = paymentstatusenum.EXPIRED
			}
			return nil
		})
		return done, StateNotPaid, err
	}

	tries, err := s.provider.Attempts(ctx, p.ID)
	if err != nil {
		return nil, "", err
	}
	if slices.ContainsFunc(tries, func(a cashfree.Attempt) bool {
		return a.Status == cashfree.StatusStarted || a.Status == cashfree.StatusPending || a.Status == cashfree.StatusSuccess
	}) {
		return &p, StatePending, nil
	}

	return &p, StateNotPaid, nil
}

// change edits a payment with its row locked.
func (s *paymentService) change(
	ctx context.Context, id string, edit func(*entity.Payment, *gorm.DB) httperror.AppError,
) (*entity.Payment, error) {
	var out *entity.Payment
	err := s.repo.Transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
		row, err := s.repo.PaymentRepository.Lock(ctx, id, tx)
		if err != nil {
			return err
		}
		if row == nil {
			return httperror.NewHTTPError(httperror.NOT_FOUND, MsgNotFound)
		}
		if err := edit(row, tx); err != nil {
			return err
		}
		row.UpdatedAt = s.now()
		out = row
		return s.repo.PaymentRepository.Save(ctx, row, tx)
	})
	if err != nil {
		return nil, errors.New(err.Message)
	}

	return out, nil
}

func (s *paymentService) purchase(p entity.Payment) plan.Purchase {
	return plan.Purchase{
		UserId: *p.UserId, PaymentId: p.ID, Product: p.Product, Kind: p.Kind, Days: p.Days, Credits: s.settings.Pack,
	}
}

func (s *paymentService) paid(ctx context.Context, p entity.Payment, order cashfree.Order) (*entity.Payment, error) {
	tries, err := s.provider.Attempts(ctx, p.ID)
	if err != nil {
		return nil, err
	}

	return s.change(ctx, p.ID, func(row *entity.Payment, tx *gorm.DB) httperror.AppError {
		if row.Status != paymentstatusenum.CREATED && row.Status != paymentstatusenum.EXPIRED {
			return nil // someone else was first
		}
		now := s.now()
		row.Status, row.PaidAt = paymentstatusenum.PAID, &now
		if i := slices.IndexFunc(tries, func(a cashfree.Attempt) bool { return a.Status == cashfree.StatusSuccess }); i >= 0 {
			id, method := tries[i].PaymentId(), tries[i].Group
			row.ProviderId, row.Method = &id, &method
		}
		problem := ""
		switch {
		case order.Currency != "INR" || order.Amount != float64(row.AmountInr):
			problem = problemAmount
		case row.UserId == nil:
			problem = plan.MsgUserNotFound
		default:
			got, err := s.plans.Grant(ctx, s.purchase(*row), tx)
			if err != nil {
				return err
			}
			row.Kind, row.PlanEndsAt, problem = got.Kind, got.EndsAt, got.Problem
		}
		if problem != "" {
			row.Problem = &problem
			logger.GetLogger().ErrorCtx(ctx, "payment %s is paid but gave nothing: %s. Refund it on the Admin page", row.ID, problem)
			return nil
		}
		logger.GetLogger().InfoCtx(ctx, "payment %s is paid: %s %s", row.ID, row.Kind, row.Product)

		return s.alerts.PlanNote(ctx, *row.UserId, s.thanks(*row), tx)
	})
}

func (s *paymentService) thanks(p entity.Payment) string {
	if p.Product == productenum.PACK {
		tailoring, referrals := s.settings.pack()
		return fmt.Sprintf("Payment received: ₹%d. %d tailored resumes and %d referral requests were added.", p.AmountInr, tailoring, referrals)
	}

	return fmt.Sprintf("Payment received: ₹%d. You have %s until %s.", p.AmountInr, p.Product.Label(), s.date(*p.PlanEndsAt))
}

func (s *paymentService) Mine(ctx context.Context, userId string) ([]PaymentResponse, httperror.AppError) {
	rows, err := s.repo.PaymentRepository.Mine(ctx, userId, nil)
	if err != nil {
		return nil, err
	}
	out := make([]PaymentResponse, 0, len(rows))
	for _, p := range rows {
		out = append(out, response(p))
	}

	return out, nil
}

func (s *paymentService) Webhook(ctx context.Context, timestamp string, signature string, body []byte) httperror.AppError {
	if !s.provider.Signed(timestamp, body, signature) {
		return httperror.NewHTTPError(httperror.UNAUTHORIZED, "bad signature")
	}
	type order struct {
		Id string `json:"order_id"`
	}
	var event struct {
		Data struct {
			Order  order `json:"order"`
			Refund order `json:"refund"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &event); err != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, "unreadable event")
	}
	id := event.Data.Order.Id
	if id == "" {
		id = event.Data.Refund.Id
	}
	p, err := s.repo.PaymentRepository.Get(ctx, id, nil)
	if err != nil {
		return err
	}
	if p == nil { // the dashboard's test event, or another shop of the same account
		logger.GetLogger().InfoCtx(ctx, "payment event for an order we don't have")
		return nil
	}
	// an answer that isn't 200 has it sent again
	if _, _, callErr := s.settle(ctx, *p); callErr != nil {
		logger.GetLogger().ErrorCtx(ctx, "settling payment %s failed: %v", p.ID, callErr)
		return httperror.NewHTTPError(httperror.SERVICE_UNAVAILABLE, "try again")
	}

	return nil
}

func (s *paymentService) All(ctx context.Context) ([]AdminPaymentResponse, httperror.AppError) {
	rows, err := s.repo.PaymentRepository.Newest(ctx, adminRows, nil)
	if err != nil {
		return nil, err
	}
	out := make([]AdminPaymentResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, AdminPaymentResponse{
			PaymentResponse: response(r.Payment), Email: valueOf(r.Email), Problem: valueOf(r.Problem), ProviderId: valueOf(r.ProviderId),
		})
	}

	return out, nil
}

// Refund returns the whole amount and takes back what the payment gave.
func (s *paymentService) Refund(ctx context.Context, adminId string, id string) (PaymentResponse, httperror.AppError) {
	p, err := s.repo.PaymentRepository.Get(ctx, id, nil)
	if err != nil {
		return PaymentResponse{}, err
	}
	if p == nil {
		return PaymentResponse{}, httperror.NewHTTPError(httperror.NOT_FOUND, MsgNotFound)
	}
	if p.Status != paymentstatusenum.PAID {
		return PaymentResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgCantRefund)
	}
	r, callErr := s.provider.Refund(ctx, p.ID, p.AmountInr)
	if callErr != nil {
		logger.GetLogger().ErrorCtx(ctx, "refunding payment %s failed: %v", p.ID, callErr)
		var refused *cashfree.Error
		if errors.As(callErr, &refused) && refused.Code == cashfree.CodeAddress {
			return PaymentResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgAddress)
		}
		if refused != nil && refused.Status < httperror.INTERNAL_SERVER_ERROR {
			return PaymentResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgRefundNo)
		}
		return PaymentResponse{}, httperror.NewHTTPError(httperror.SERVICE_UNAVAILABLE, MsgRefundLater)
	}
	if failed(r) {
		return PaymentResponse{}, httperror.NewHTTPError(httperror.CONFLICT, MsgRefundNo)
	}
	done, changeErr := s.change(ctx, p.ID, func(row *entity.Payment, tx *gorm.DB) httperror.AppError {
		if row.Status != paymentstatusenum.PAID {
			return nil
		}
		if row.Problem == nil && row.UserId != nil {
			if err := s.plans.Revoke(ctx, s.purchase(*row), tx); err != nil {
				return err
			}
		}
		s.refunded(row, r)
		return nil
	})
	if changeErr != nil {
		return PaymentResponse{}, httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "saving the refund failed; press Refund again")
	}
	logger.GetLogger().InfoCtx(ctx, "admin %s refunded payment %s (₹%d): %s", adminId, p.ID, p.AmountInr, r.Status)

	return response(*done), nil
}

// failed says whether a refund won't happen any more.
func failed(r cashfree.Refund) bool {
	return slices.Contains([]string{"CANCELLED", "REJECTED", "FAILED"}, r.Status)
}

func (s *paymentService) refunded(row *entity.Payment, r cashfree.Refund) {
	row.Status = paymentstatusenum.REFUND_PENDING
	if r.Status == cashfree.StatusSuccess {
		now := s.now()
		row.Status, row.RefundedAt = paymentstatusenum.REFUNDED, &now
	}
}

func (s *paymentService) settleRefund(ctx context.Context, p entity.Payment) (*entity.Payment, error) {
	r, err := s.provider.RefundStatus(ctx, p.ID)
	if err != nil {
		return nil, err
	}

	return s.change(ctx, p.ID, func(row *entity.Payment, _ *gorm.DB) httperror.AppError {
		if row.Status != paymentstatusenum.REFUND_PENDING {
			return nil
		}
		if s.refunded(row, r); failed(r) { // the money didn't go back: it has to be returned another way
			problem := problemRefund + r.Status + " " + r.Why
			row.Problem = &problem
			row.Status = paymentstatusenum.PAID
			logger.GetLogger().ErrorCtx(ctx, "refund of payment %s failed: %s %s", row.ID, r.Status, r.Why)
		}
		return nil
	})
}

func (s *paymentService) Settle(ctx context.Context) httperror.AppError {
	if s.provider.Configured() {
		rows, err := s.repo.PaymentRepository.Unsettled(ctx, s.now().Add(-s.settings.SettleWait), settleBatch, nil)
		if err != nil {
			return err
		}
		for _, p := range rows {
			if p.Test == s.provider.Live() { // made with the other keys, which can't read it
				continue
			}
			if _, _, err := s.settle(ctx, p); err != nil {
				logger.GetLogger().WarnCtx(ctx, "settling payment %s failed: %v", p.ID, err)
			}
		}
	}

	return s.repo.Transactor.WithTransaction(ctx, func(tx *gorm.DB) httperror.AppError {
		const lastDay = 24 * time.Hour
		ending, err := s.repo.PlanRepository.Ending(ctx, s.now(), s.settings.Remind, lastDay, tx)
		if err != nil {
			return err
		}
		for _, e := range ending {
			text := fmt.Sprintf("Your %s plan ends on %s. Nothing you made is deleted.", e.Plan.Label(), s.date(e.EndsAt))
			if s.settings.Enabled && s.provider.Live() {
				text += " Renew it to keep it going: " + s.settings.WebBaseURL + "/plans"
			}
			if err := s.alerts.PlanNote(ctx, e.UserId, text, tx); err != nil {
				return err
			}
		}
		return nil
	})
}

func valueOf(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}

func response(p entity.Payment) PaymentResponse {
	return PaymentResponse{
		Id: p.ID, Product: p.Product, Kind: p.Kind, AmountInr: p.AmountInr, FullInr: p.FullInr, Coupon: p.CouponCode,
		Status: p.Status, Test: p.Test, Method: valueOf(p.Method),
		PlanEndsAt: p.PlanEndsAt, PaidAt: p.PaidAt, RefundedAt: p.RefundedAt, CreatedAt: p.CreatedAt,
		Stuck: p.Problem != nil && p.Status == paymentstatusenum.PAID,
	}
}
