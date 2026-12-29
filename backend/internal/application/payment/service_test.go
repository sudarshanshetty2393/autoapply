package payment

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/plan"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/plan/plantest"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/featureenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/paymentstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/planenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/productenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/roleenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/cashfree"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/testutil"
)

const day = 24 * time.Hour

// fakeCashfree keeps orders in memory; pay makes one paid.
type fakeCashfree struct {
	mu       sync.Mutex
	live     bool
	orders   map[string]cashfree.Order
	attempts map[string][]cashfree.Attempt
	refund   cashfree.Refund
	err      error
	made     cashfree.NewOrder
	stuck    bool // orders can't be closed: the bank is still deciding
}

func (f *fakeCashfree) Configured() bool { return true }
func (f *fakeCashfree) Live() bool       { return f.live }
func (f *fakeCashfree) Mode() string     { return "sandbox" }
func (f *fakeCashfree) CreateOrder(_ context.Context, o cashfree.NewOrder) (cashfree.Order, error) {
	if f.err != nil {
		return cashfree.Order{}, f.err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.made = o
	f.orders[o.Id] = cashfree.Order{Status: cashfree.OrderActive, Amount: float64(o.AmountInr), Currency: "INR", SessionId: "s"}
	return f.orders[o.Id], nil
}

func (f *fakeCashfree) Order(_ context.Context, id string) (cashfree.Order, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return cashfree.Order{}, f.err
	}
	o, found := f.orders[id]
	if !found {
		return o, cashfree.ErrNotFound
	}
	return o, nil
}

func (f *fakeCashfree) EndOrder(_ context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if o := f.orders[id]; o.Status == cashfree.OrderActive && !f.stuck {
		o.Status = cashfree.OrderTerminated
		f.orders[id] = o
	}
	return nil
}

func (f *fakeCashfree) Attempts(_ context.Context, id string) ([]cashfree.Attempt, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.attempts[id], nil
}

func (f *fakeCashfree) Refund(context.Context, string, int) (cashfree.Refund, error) {
	return f.refund, f.err
}

func (f *fakeCashfree) RefundStatus(context.Context, string) (cashfree.Refund, error) {
	return f.refund, f.err
}

func (f *fakeCashfree) Signed(_ string, _ []byte, signature string) bool { return signature == "good" }

func (f *fakeCashfree) attempt(id, status string) {
	f.attempts[id] = append(f.attempts[id], cashfree.Attempt{Id: []byte(`"99"`), Status: status, Group: "upi"})
}

func (f *fakeCashfree) pay(id string) {
	o := f.orders[id]
	o.Status = cashfree.OrderPaid
	f.orders[id] = o
	f.attempt(id, cashfree.StatusSuccess)
}

type notes struct {
	of    string // only this user's
	texts []string
}

func (n *notes) PlanNote(_ context.Context, userId string, text string, _ *gorm.DB) httperror.AppError {
	if userId == n.of {
		n.texts = append(n.texts, text)
	}
	return nil
}

type env struct {
	tx    *gorm.DB
	svc   *paymentService
	plans plan.PlanService
	cf    *fakeCashfree
	notes *notes
	me    string
}

func newEnv(t *testing.T) *env {
	t.Helper()
	return envOn(testutil.TxDB(t), func(tx *gorm.DB) string { return testutil.CreateUser(t, tx, "buyer@example.test").ID })
}

func envOn(tx *gorm.DB, user func(*gorm.DB) string) *env {
	e := &env{
		tx: tx, plans: plantest.New(tx), notes: &notes{},
		cf: &fakeCashfree{live: true, orders: map[string]cashfree.Order{}, attempts: map[string][]cashfree.Attempt{}},
	}
	e.svc = NewPaymentService(repository.NewRepository(tx), e.plans, e.cf, e.notes, Settings{
		Enabled: true, PlanDays: 30, OrderTime: 30 * time.Minute, SettleWait: 0, MaxPerHour: 50, Remind: 3 * day, MaxAhead: 366 * day,
		Prices:     map[productenum.Product]int{productenum.PRO: 499, productenum.PRO_PLUS: 899, productenum.PACK: 99},
		Pack:       map[featureenum.Feature]int{featureenum.TAILORING: 10, featureenum.REFERRALS: 5},
		WebBaseURL: "https://jobs.example.test", Location: time.UTC,
	}).(*paymentService)
	e.me = user(tx)
	e.notes.of = e.me

	return e
}

func ok(t *testing.T, err httperror.AppError) {
	t.Helper()
	if err != nil {
		t.Fatalf("%d %s", err.Code, err.Message)
	}
}

func (e *env) offer(t *testing.T, p productenum.Product) Offer {
	t.Helper()
	r, err := e.svc.Offers(t.Context(), e.me)
	ok(t, err)
	for _, o := range r.Offers {
		if o.Product == p {
			return o
		}
	}
	t.Fatalf("no offer of %s", p)
	return Offer{}
}

func (e *env) start(t *testing.T, p productenum.Product) string {
	t.Helper()
	r, err := e.svc.Start(t.Context(), e.me, StartRequest{Product: string(p), AmountInr: e.offer(t, p).AmountInr, Phone: "+91 98765 43210"})
	ok(t, err)
	return r.Id
}

func (e *env) buy(t *testing.T, p productenum.Product) CheckResponse {
	t.Helper()
	id := e.start(t, p)
	e.cf.pay(id)
	r, err := e.svc.Check(t.Context(), e.me, id)
	ok(t, err)
	return r
}

func (e *env) access(t *testing.T) plan.Access {
	t.Helper()
	a, err := e.plans.Access(t.Context(), e.me)
	ok(t, err)
	return a
}

func near(t *testing.T, got *time.Time, want time.Time) {
	t.Helper()
	if got == nil || got.Sub(want).Abs() > time.Minute {
		t.Errorf("ends %v, want %v", got, want)
	}
}

func TestBuyRenewUpgrade(t *testing.T) {
	e := newEnv(t)
	now := time.Now()
	id := e.start(t, productenum.PRO)
	if e.cf.made.Phone != "9876543210" || e.cf.made.AmountInr != 499 || e.cf.made.NotifyURL != "https://jobs.example.test/api/v1/payments/webhook" {
		t.Errorf("order %+v", e.cf.made)
	}
	r, err := e.svc.Check(t.Context(), e.me, id)
	ok(t, err)
	if r.State != StateNotPaid || e.access(t).Plan != planenum.FREE {
		t.Fatalf("before paying: %+v", r)
	}
	e.cf.attempt(id, "FAILED")
	if r, _ = e.svc.Check(t.Context(), e.me, id); r.State != StateNotPaid {
		t.Errorf("a refused card: %+v", r)
	}
	e.cf.attempt(id, cashfree.StatusStarted)
	if r, _ = e.svc.Check(t.Context(), e.me, id); r.State != StatePending {
		t.Errorf("a waiting bank: %+v", r)
	}
	e.cf.pay(id)
	for range 3 { // the browser, the webhook and the worker all ask: it is given once
		r, err = e.svc.Check(t.Context(), e.me, id)
		ok(t, err)
	}
	a := e.access(t)
	if r.State != StatePaid || r.Payment.Method != "upi" || a.Plan != planenum.PRO || len(e.notes.texts) != 1 {
		t.Fatalf("paid: %+v, on %s, told %v", r, a.Plan, e.notes.texts)
	}
	near(t, a.EndsAt, now.Add(30*day))

	if o := e.offer(t, productenum.PRO); o.Kind != productenum.RENEW || o.AmountInr != 499 {
		t.Errorf("renewing: %+v", o)
	}
	e.buy(t, productenum.PRO)
	near(t, e.access(t).EndsAt, now.Add(60*day))

	// 60 days of the difference of ₹400 for 30 days
	o := e.offer(t, productenum.PRO_PLUS)
	if o.Kind != productenum.UPGRADE || o.AmountInr != 800 {
		t.Errorf("moving up: %+v", o)
	}
	e.buy(t, productenum.PRO_PLUS)
	a = e.access(t)
	near(t, a.EndsAt, now.Add(60*day))
	if a.Plan != planenum.PRO_PLUS {
		t.Errorf("on %s", a.Plan)
	}
	if o := e.offer(t, productenum.PRO); o.Refused == "" {
		t.Error("Pro was offered to someone on Pro+")
	}
	if _, err := e.svc.Start(t.Context(), e.me, StartRequest{Product: "PRO", AmountInr: 499, Phone: "9876543210"}); err == nil ||
		err.Code != httperror.CONFLICT {
		t.Errorf("buying Pro on Pro+: %v", err)
	}
	mine, err := e.svc.Mine(t.Context(), e.me)
	ok(t, err)
	if len(mine) != 3 {
		t.Errorf("%d payments listed", len(mine))
	}
}

func TestUpgradeCostsLessAsDaysPass(t *testing.T) {
	e := newEnv(t)
	now := time.Now()
	ok(t, repository.NewPlanRepository(e.tx).Save(t.Context(), entity.UserPlan{
		UserId: e.me, Plan: planenum.PRO, StartsAt: now.Add(-20 * day), EndsAt: now.Add(10 * day),
	}, nil))
	o := e.offer(t, productenum.PRO_PLUS)
	if o.AmountInr != 134 || o.Days != 10 { // 400 × 10/30, rounded up
		t.Errorf("10 days left: %+v", o)
	}
	if _, err := e.svc.Start(t.Context(), e.me, StartRequest{Product: "PRO_PLUS", AmountInr: 100, Phone: "9876543210"}); err == nil {
		t.Error("a price that isn't ours was taken")
	}
	// the same upgrade paid twice: the second gives nothing and waits for a refund
	first, second := e.start(t, productenum.PRO_PLUS), e.start(t, productenum.PRO_PLUS)
	e.cf.pay(first)
	e.cf.pay(second)
	_, err := e.svc.Check(t.Context(), e.me, first)
	ok(t, err)
	r, err := e.svc.Check(t.Context(), e.me, second)
	ok(t, err)
	if !r.Payment.Stuck {
		t.Errorf("a second upgrade: %+v", r)
	}
	near(t, e.access(t).EndsAt, now.Add(10*day))
}

func TestPackCreditsComeAfterThePlansOwn(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	if o := e.offer(t, productenum.PACK); o.Refused == "" {
		t.Error("a pack was offered on Free")
	}
	e.buy(t, productenum.PRO)
	pack := e.buy(t, productenum.PACK)
	left := func() int {
		l, err := e.plans.Left(ctx, e.me, featureenum.REFERRALS, "")
		ok(t, err)
		return l.Credits
	}
	if left() != 16 {
		t.Fatalf("%d left with a pack, want 11 + 5", left())
	}
	for i := range 13 {
		ok(t, e.plans.Take(ctx, e.me, featureenum.REFERRALS, string(rune('a'+i)), nil))
	}
	mine, err := e.plans.Get(ctx, e.me)
	ok(t, err)
	for _, f := range mine.Features {
		if f.Feature == featureenum.REFERRALS && (f.Used != 11 || f.Extra != 3 || f.Left != 3) {
			t.Errorf("after 13: %+v", f)
		}
	}
	// the next period: the plan's own are back and what is left of the pack stays
	must(t, e.tx.Exec(`UPDATE user_plans SET starts_at = starts_at - interval '31 days', ends_at = ends_at + interval '30 days' WHERE user_id = ?`, e.me).Error)
	must(t, e.tx.Exec(`UPDATE plan_uses SET created_at = created_at - interval '31 days' WHERE user_id = ?`, e.me).Error)
	must(t, e.tx.Exec(`UPDATE plan_extras SET created_at = created_at - interval '31 days' WHERE user_id = ?`, e.me).Error)
	must(t, e.tx.Exec(`UPDATE plan_uses SET created_at = created_at + interval '1 minute' WHERE user_id = ?`, e.me).Error)
	if left() != 14 {
		t.Errorf("%d left in the next period, want 11 + 3", left())
	}
	// used up for good
	for i := range 14 {
		ok(t, e.plans.Take(ctx, e.me, featureenum.REFERRALS, string(rune('A'+i)), nil))
	}
	if err := e.plans.Take(ctx, e.me, featureenum.REFERRALS, "z", nil); err == nil || err.Code != httperror.PAYMENT_REQUIRED {
		t.Errorf("one too many: %v", err)
	}
	// a new plan after this one ended starts without them
	e.cf.refund = cashfree.Refund{Status: cashfree.StatusSuccess}
	_, err = e.svc.Refund(ctx, "admin", pack.Payment.Id)
	ok(t, err)
	if left() != 0 {
		t.Errorf("%d left after the pack's refund", left())
	}
}

func TestRefundsTakeBackWhatWasGiven(t *testing.T) {
	e := newEnv(t)
	ctx, now := t.Context(), time.Now()
	first := e.buy(t, productenum.PRO)
	second := e.buy(t, productenum.PRO)
	up := e.buy(t, productenum.PRO_PLUS)

	e.cf.refund = cashfree.Refund{Status: "REJECTED"}
	if _, err := e.svc.Refund(ctx, "admin", up.Payment.Id); err == nil || e.access(t).Plan != planenum.PRO_PLUS {
		t.Error("a refused refund took the plan")
	}
	e.cf.err = &cashfree.Error{Status: 403, Code: cashfree.CodeAddress}
	if _, err := e.svc.Refund(ctx, "admin", up.Payment.Id); err == nil || err.Message != MsgAddress {
		t.Errorf("a server Cashfree doesn't know: %v", err)
	}
	e.cf.err = nil
	e.cf.refund = cashfree.Refund{Status: cashfree.StatusPending}
	r, err := e.svc.Refund(ctx, "admin", up.Payment.Id)
	ok(t, err)
	if r.Status != paymentstatusenum.REFUND_PENDING || e.access(t).Plan != planenum.PRO {
		t.Errorf("refunded upgrade: %+v", r)
	}
	e.cf.refund = cashfree.Refund{Status: cashfree.StatusSuccess}
	ok(t, e.svc.Settle(ctx))
	if p, _ := e.svc.repo.PaymentRepository.Get(ctx, up.Payment.Id, nil); p.Status != paymentstatusenum.REFUNDED || p.RefundedAt == nil {
		t.Errorf("after the bank: %+v", p)
	}
	_, err = e.svc.Refund(ctx, "admin", second.Payment.Id)
	ok(t, err)
	near(t, e.access(t).EndsAt, now.Add(30*day))
	if _, err := e.svc.Refund(ctx, "admin", second.Payment.Id); err == nil {
		t.Error("refunded twice")
	}
	_, err = e.svc.Refund(ctx, "admin", first.Payment.Id)
	ok(t, err)
	if e.access(t).Plan != planenum.FREE {
		t.Error("the plan stayed after its refund")
	}
}

func TestWebhookOnlyAsks(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	id := e.start(t, productenum.PRO)
	body := []byte(`{"type":"PAYMENT_SUCCESS_WEBHOOK","data":{"order":{"order_id":"` + id + `"},"payment":{"payment_status":"SUCCESS"}}}`)
	if err := e.svc.Webhook(ctx, "1", "forged", body); err == nil || err.Code != httperror.UNAUTHORIZED {
		t.Errorf("a forged event: %v", err)
	}
	ok(t, e.svc.Webhook(ctx, "1", "good", body)) // says paid, but Cashfree's own order doesn't
	if e.access(t).Plan != planenum.FREE {
		t.Fatal("a webhook alone gave a plan")
	}
	e.cf.pay(id)
	e.cf.err = errors.New("down")
	if err := e.svc.Webhook(ctx, "1", "good", body); err == nil {
		t.Error("an event that couldn't be handled was taken, so it won't come again")
	}
	e.cf.err = nil
	ok(t, e.svc.Webhook(ctx, "1", "good", body))
	if e.access(t).Plan != planenum.PRO {
		t.Error("the paid plan didn't start")
	}
	ok(t, e.svc.Webhook(ctx, "1", "good", []byte(`{"data":{"test_object":{}}}`)))
}

func TestClosedPageStillGivesThePlan(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	paidId, left := e.start(t, productenum.PRO), e.start(t, productenum.PRO)
	e.cf.pay(paidId)
	o := e.cf.orders[left]
	o.Status = cashfree.OrderExpired
	e.cf.orders[left] = o
	e.svc.now = func() time.Time { return time.Now().Add(time.Second) }
	ok(t, e.svc.Settle(ctx))
	if e.access(t).Plan != planenum.PRO {
		t.Error("the worker didn't finish the payment")
	}
	if p, _ := e.svc.repo.PaymentRepository.Get(ctx, left, nil); p.Status != paymentstatusenum.EXPIRED {
		t.Errorf("an order nobody paid: %s", p.Status)
	}
}

func TestWrongAmountAndOtherPeople(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	id := e.start(t, productenum.PRO_PLUS)
	o := e.cf.orders[id]
	o.Amount = 1
	e.cf.orders[id] = o
	e.cf.pay(id)
	other := testutil.CreateUser(t, e.tx, "other-buyer@example.test").ID
	if _, err := e.svc.Check(ctx, other, id); err == nil || err.Code != httperror.NOT_FOUND {
		t.Errorf("someone else's payment: %v", err)
	}
	r, err := e.svc.Check(ctx, e.me, id)
	ok(t, err)
	if !r.Payment.Stuck || e.access(t).Plan != planenum.FREE {
		t.Errorf("₹1 for Pro+: %+v", r)
	}
	all, err := e.svc.All(ctx)
	ok(t, err)
	if all[0].Problem == "" || all[0].Email != "buyer@example.test" {
		t.Errorf("admin list: %+v", all[0])
	}
	if _, err := e.svc.Start(ctx, e.me, StartRequest{Product: "PRO", AmountInr: 499, Phone: "12345"}); err == nil || err.Message != MsgBadPhone {
		t.Errorf("bad phone: %v", err)
	}
}

func TestWhoCanBuy(t *testing.T) {
	e := newEnv(t)
	try := func() httperror.AppError {
		_, err := e.svc.Start(t.Context(), e.me, StartRequest{Product: "PRO", AmountInr: 499, Phone: "9876543210"})
		return err
	}
	e.svc.settings.Enabled = false
	if err := try(); err == nil || err.Message != MsgOff {
		t.Errorf("switched off: %v", err)
	}
	e.svc.settings.Enabled, e.cf.live = true, false
	if err := try(); err == nil || err.Message != MsgOff { // or anyone would get Pro with a test card
		t.Errorf("test keys, not an admin: %v", err)
	}
	must(t, e.tx.Model(&entity.User{}).Where("id = ?", e.me).Update("role", roleenum.ADMIN).Error)
	ok(t, try())
}

func TestUsersAreToldOnceAtThreeDaysAndOnTheLast(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	e.buy(t, productenum.PRO)
	e.notes.texts = nil
	at := func(d time.Duration, want int) {
		t.Helper()
		e.svc.now = func() time.Time { return time.Now().Add(d) }
		ok(t, e.svc.Settle(ctx))
		mine := 0
		for _, text := range e.notes.texts {
			if strings.HasPrefix(text, "Your Pro plan ends on") {
				mine++
			}
		}
		if mine != want {
			t.Errorf("after %v: told %d times, want %d", d, mine, want)
		}
	}
	at(20*day, 0)
	at(27*day+time.Hour, 1)
	at(28*day, 1)
	at(29*day+time.Hour, 2)
	at(29*day+2*time.Hour, 2)
	at(31*day, 2)
}

// TestPaidAtTheSameMoment needs real connections side by side, so it writes for real and cleans up.
func TestPaidAtTheSameMoment(t *testing.T) {
	db := testutil.BaseDB(t)
	me := entity.User{Email: "pay-race-" + entity.NewID() + "@example.test", Role: roleenum.USER, Status: "ACTIVE"}
	must(t, db.Create(&me).Error)
	e := envOn(db, func(*gorm.DB) string { return me.ID })
	id := e.start(t, productenum.PRO)
	t.Cleanup(func() {
		db.Where("id = ?", id).Delete(&entity.Payment{})
		db.Unscoped().Delete(&me)
	})
	e.cf.pay(id)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() { _, _ = e.svc.Check(context.WithoutCancel(t.Context()), me.ID, id) })
	}
	wg.Wait()
	near(t, e.access(t).EndsAt, time.Now().Add(30*day))
	if len(e.notes.texts) != 1 {
		t.Errorf("given %d times", len(e.notes.texts))
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
