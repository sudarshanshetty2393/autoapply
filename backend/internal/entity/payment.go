package entity

import (
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/featureenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/paymentstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/productenum"
)

// Payment is one purchase. Its ID is also the order's id at the payment provider. It is kept, without the user, when
// the account is deleted.
type Payment struct {
	ID         string
	UserId     *string
	Product    productenum.Product
	Kind       productenum.Kind
	AmountInr  int // paid
	FullInr    int // before the coupon
	CouponId   *string
	CouponCode string
	Days       int // of the plan this pays for
	Status     paymentstatusenum.PaymentStatus
	Test       bool    // made with the provider's test keys: no money moved
	ProviderId *string // the provider's id of the payment that went through
	Method     *string
	Problem    *string // why it was paid but gave nothing, or why a refund failed: an admin has to look
	PlanEndsAt *time.Time
	PaidAt     *time.Time
	RefundedAt *time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// PlanExtra is credits from a pack. They count from CreatedAt until the plan they were added to ends.
type PlanExtra struct {
	ID        string
	UserId    string
	PaymentId string
	Feature   featureenum.Feature
	Amount    int
	CreatedAt time.Time
}
