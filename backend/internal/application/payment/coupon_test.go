package payment

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/planenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/productenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/roleenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/testutil"
)

func (e *env) coupon(t *testing.T, code string, percent, uses int) CouponResponse {
	t.Helper()
	c, err := e.svc.SaveCoupon(t.Context(), "admin", "", CouponRequest{Code: code, PercentOff: percent, MaxUses: uses, Active: true})
	ok(t, err)
	return c
}

func (e *env) with(t *testing.T, userId, coupon string, amount int) (StartResponse, httperror.AppError) {
	t.Helper()
	return e.svc.Start(t.Context(), userId, StartRequest{Product: "PRO", AmountInr: amount, Phone: "9876543210", Coupon: coupon})
}

func refused(t *testing.T, err httperror.AppError, want string) {
	t.Helper()
	if err == nil || err.Message != want {
		t.Errorf("got %v, want %q", err, want)
	}
}

func TestCouponIsUsedUpByPayingOnly(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	other := testutil.CreateUser(t, e.tx, "coupon-other@example.test").ID
	c := e.coupon(t, " first2 ", 50, 2)
	if c.Code != "FIRST2" {
		t.Errorf("stored as %q", c.Code)
	}
	q, err := e.svc.Quote(ctx, e.me, QuoteRequest{Product: "PRO", Coupon: "First2"})
	ok(t, err)
	if q.AmountInr != 250 || q.FullInr != 499 {
		t.Errorf("half of 499: %+v", q)
	}
	_, err = e.with(t, e.me, "FIRST2", 100)
	if err == nil {
		t.Error("a price that isn't ours was taken")
	}

	// two tries of one user hold one use, and the first can't be paid any more
	first, err := e.with(t, e.me, "first2", 250)
	ok(t, err)
	second, err := e.with(t, e.me, "FIRST2", 250)
	ok(t, err)
	if e.cf.orders[first.Id].Status != "TERMINATED" || e.cf.made.AmountInr != 250 {
		t.Errorf("first try %+v, asked for %d", e.cf.orders[first.Id], e.cf.made.AmountInr)
	}
	theirs, err := e.with(t, other, "FIRST2", 250)
	ok(t, err)
	third := testutil.CreateUser(t, e.tx, "coupon-third@example.test").ID
	_, err = e.with(t, third, "FIRST2", 250)
	refused(t, err, MsgCouponHeld)

	e.cf.pay(second.Id)
	r, err := e.svc.Check(ctx, e.me, second.Id)
	ok(t, err)
	if r.Payment.Coupon != "FIRST2" || r.Payment.AmountInr != 250 || r.Payment.FullInr != 499 || r.Payment.Stuck || e.access(t).Plan != planenum.PRO {
		t.Errorf("paid with a coupon: %+v", r.Payment)
	}
	e.cf.pay(theirs.Id)
	_, err = e.svc.Check(ctx, other, theirs.Id)
	ok(t, err)
	_, err = e.with(t, third, "FIRST2", 250)
	refused(t, err, MsgCouponUsedUp)
	all, err := e.svc.Coupons(ctx)
	ok(t, err)
	if all[0].Used != 2 || all[0].Held != 0 {
		t.Errorf("%+v", all[0])
	}

	// more uses open it again; one person may use it more than once
	_, err = e.svc.SaveCoupon(ctx, "admin", c.Id, CouponRequest{Code: "FIRST2", PercentOff: 50, MaxUses: 3, Active: true})
	ok(t, err)
	_, err = e.with(t, e.me, "FIRST2", 250)
	ok(t, err)
}

func TestCouponRefusals(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	_, err := e.with(t, e.me, "NOPE", 499)
	refused(t, err, MsgNoCoupon)
	c := e.coupon(t, "SAVE20", 20, 5)
	_, err = e.svc.SaveCoupon(ctx, "admin", "", CouponRequest{Code: "save20", PercentOff: 10, MaxUses: 1})
	refused(t, err, MsgCouponTaken)
	_, err = e.svc.SaveCoupon(ctx, "admin", "", CouponRequest{Code: "SAVE 20%", PercentOff: 10, MaxUses: 1})
	refused(t, err, MsgCouponCode)
	_, err = e.svc.SaveCoupon(ctx, "admin", c.Id, CouponRequest{Code: "SAVE30", PercentOff: 30, MaxUses: 5}) // nobody used it yet
	ok(t, err)
	_, err = e.with(t, e.me, "SAVE30", 499)
	refused(t, err, MsgCouponOff)
	_, err = e.svc.SaveCoupon(ctx, "admin", c.Id, CouponRequest{Code: "SAVE30", PercentOff: 30, MaxUses: 5, Active: true})
	ok(t, err)

	// Cashfree is down: the use isn't lost
	e.cf.err = errors.New("down")
	if _, err = e.with(t, e.me, "SAVE30", 350); err == nil {
		t.Fatal("started without an order")
	}
	e.cf.err = nil
	if all, _ := e.svc.Coupons(ctx); all[0].Held != 0 {
		t.Errorf("held after a failed start: %+v", all[0])
	}
	start, err := e.with(t, e.me, "SAVE30", 350)
	ok(t, err)
	e.cf.stuck = true // the bank is still deciding on the first
	_, err = e.with(t, e.me, "SAVE30", 350)
	refused(t, err, MsgCouponOpen)
	e.cf.pay(start.Id)
	_, err = e.svc.Check(ctx, e.me, start.Id)
	ok(t, err)
	_, err = e.svc.SaveCoupon(ctx, "admin", c.Id, CouponRequest{Code: "SAVE30", PercentOff: 90, MaxUses: 5, Active: true})
	refused(t, err, MsgCouponLocked)
}

func TestDiscounted(t *testing.T) {
	for _, c := range [][3]int{{499, 20, 400}, {499, 50, 250}, {899, 10, 810}, {99, 99, 1}, {1, 99, 1}, {100, 25, 75}} {
		if got := discounted(c[0], c[1]); got != c[2] {
			t.Errorf("%d less %d%% = %d, want %d", c[0], c[1], got, c[2])
		}
	}
}

// TestTheLastUseGoesToOnePerson needs real connections side by side, so it writes for real and cleans up.
func TestTheLastUseGoesToOnePerson(t *testing.T) {
	db := testutil.BaseDB(t)
	e := envOn(db, func(*gorm.DB) string { return "" })
	c := e.coupon(t, "RACE"+entity.NewID(), 50, 3)
	var users []entity.User
	for range 8 {
		u := entity.User{Email: "coupon-race-" + entity.NewID() + "@example.test", Role: roleenum.USER, Status: "ACTIVE"}
		must(t, db.Create(&u).Error)
		users = append(users, u)
	}
	t.Cleanup(func() {
		db.Exec("DELETE FROM payments WHERE coupon_id = ?", c.Id)
		db.Exec("DELETE FROM coupons WHERE id = ?", c.Id)
		for _, u := range users {
			db.Unscoped().Delete(&u)
		}
	})
	var got atomic.Int32
	var wg sync.WaitGroup
	for _, u := range users {
		wg.Go(func() {
			if _, err := e.svc.Start(t.Context(), u.ID, StartRequest{
				Product: string(productenum.PRO), AmountInr: 250, Phone: "9876543210", Coupon: c.Code,
			}); err == nil {
				got.Add(1)
			}
		})
	}
	wg.Wait()
	if got.Load() != 3 {
		t.Errorf("%d people got one of 3 uses", got.Load())
	}
}
