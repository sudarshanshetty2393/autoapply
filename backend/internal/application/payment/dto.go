package payment

import (
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/featureenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/paymentstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/productenum"
)

// Settings come from PAYMENT_* env settings.
type Settings struct {
	Enabled bool
	// TestForAll: with the provider's test keys everyone can buy (only on a local server); otherwise only admins
	TestForAll bool
	Prices     map[productenum.Product]int // rupees
	PlanDays   int
	Pack       map[featureenum.Feature]int
	OrderTime  time.Duration
	SettleWait time.Duration // a payment without a result is asked for after this
	MaxPerHour int
	Remind     time.Duration // how long before the end of a plan its user is told first
	MaxAhead   time.Duration // how far ahead a plan can be paid
	WebBaseURL string
	Location   *time.Location
}

// Offer is one thing the user could buy now.
type Offer struct {
	Product   productenum.Product `json:"product" enums:"PRO,PRO_PLUS,PACK"`
	Kind      productenum.Kind    `json:"kind" enums:"NEW,RENEW,UPGRADE,CREDITS"`
	AmountInr int                 `json:"amountInr"`
	Days      int                 `json:"days"`                           // of the plan this pays for
	EndsAt    *time.Time          `json:"endsAt" extensions:"x-nullable"` // when the plan would end
	Refused   string              `json:"refused"`                        // why it can't be bought now; "" when it can
}

type OffersResponse struct {
	// Enabled: this user can buy
	Enabled bool `json:"enabled"`
	// Test: test keys are in use and no money moves
	Test   bool    `json:"test"`
	Offers []Offer `json:"offers"`
	// PackCredits are what a pack adds
	PackTailoring int `json:"packTailoring"`
	PackReferrals int `json:"packReferrals"`
}

type StartRequest struct {
	Product string `json:"product" validate:"required,oneof=PRO PRO_PLUS PACK"`
	// AmountInr is the price the user saw: refused when it is another one by now
	AmountInr int    `json:"amountInr" validate:"required,gte=1"`
	Phone     string `json:"phone" validate:"required,max=20"` // the payment provider asks for it
	Coupon    string `json:"coupon" validate:"max=40"`
}

// StartResponse opens the provider's page.
type StartResponse struct {
	Id        string `json:"id"`
	SessionId string `json:"sessionId"`
	Mode      string `json:"mode" enums:"production,sandbox"`
}

type PaymentResponse struct {
	Id         string                          `json:"id"`
	Product    productenum.Product             `json:"product" enums:"PRO,PRO_PLUS,PACK"`
	Kind       productenum.Kind                `json:"kind" enums:"NEW,RENEW,UPGRADE,CREDITS"`
	AmountInr  int                             `json:"amountInr"`
	FullInr    int                             `json:"fullInr"` // before the coupon
	Coupon     string                          `json:"coupon"`  // "" without one
	Status     paymentstatusenum.PaymentStatus `json:"status" enums:"CREATED,PAID,EXPIRED,REFUND_PENDING,REFUNDED"`
	Test       bool                            `json:"test"`
	Method     string                          `json:"method"`
	PlanEndsAt *time.Time                      `json:"planEndsAt" extensions:"x-nullable"`
	PaidAt     *time.Time                      `json:"paidAt" extensions:"x-nullable"`
	RefundedAt *time.Time                      `json:"refundedAt" extensions:"x-nullable"`
	CreatedAt  time.Time                       `json:"createdAt"`
	// Stuck: paid, but it gave nothing; an admin returns the money
	Stuck bool `json:"stuck"`
}

type CheckResponse struct {
	State   string          `json:"state" enums:"PAID,PENDING,NOT_PAID"`
	Payment PaymentResponse `json:"payment"`
}

// AdminPaymentResponse is one payment, for admins.
type AdminPaymentResponse struct {
	PaymentResponse
	Email      string `json:"email"`      // "" when the account is gone
	Problem    string `json:"problem"`    // what an admin has to look at
	ProviderId string `json:"providerId"` // to find it in the Cashfree dashboard
}

// pack is what a credit pack adds: tailored resumes and referral requests.
func (s Settings) pack() (int, int) {
	return s.Pack[featureenum.TAILORING], s.Pack[featureenum.REFERRALS]
}
