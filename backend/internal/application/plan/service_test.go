package plan_test

import (
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/plan"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/plan/plantest"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/featureenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/planenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/roleenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/testutil"
)

func refused(t *testing.T, err httperror.AppError, says string) {
	t.Helper()
	if err == nil || err.Code != httperror.PAYMENT_REQUIRED || !strings.Contains(err.Message, says) {
		t.Errorf("got %v, want a 402 saying %q", err, says)
	}
}

func ok(t *testing.T, err httperror.AppError) {
	t.Helper()
	if err != nil {
		t.Fatal(err.Message)
	}
}

func TestCreditsRunOutPerItemAndComeBack(t *testing.T) {
	tx, ctx := testutil.TxDB(t), t.Context()
	svc := plantest.New(tx)
	me := testutil.CreateUser(t, tx, "free@example.test").ID
	other := testutil.CreateUser(t, tx, "free-other@example.test").ID

	for _, job := range []string{"a", "b", "c"} {
		ok(t, svc.Take(ctx, me, featureenum.TAILORING, job, nil))
	}
	ok(t, svc.Take(ctx, me, featureenum.TAILORING, "a", nil)) // the second try on a's credit
	refused(t, svc.Take(ctx, me, featureenum.TAILORING, "a", nil), "Pro gives 30 a month")
	refused(t, svc.Take(ctx, me, featureenum.TAILORING, "d", nil), "3 tailored resumes")
	ok(t, svc.Take(ctx, other, featureenum.TAILORING, "d", nil)) // someone else's credits are their own

	left, err := svc.Left(ctx, me, featureenum.TAILORING, "b")
	ok(t, err)
	if left != (plan.Left{Credits: 0, Tries: 1}) {
		t.Errorf("left %+v", left)
	}
	svc.GiveBack(ctx, me, featureenum.TAILORING, "a") // one try
	if left, _ = svc.Left(ctx, me, featureenum.TAILORING, "a"); left.Tries != 1 || left.Credits != 0 {
		t.Errorf("after giving back a try: %+v", left)
	}
	svc.GiveBack(ctx, me, featureenum.TAILORING, "c") // the whole credit
	ok(t, svc.Take(ctx, me, featureenum.TAILORING, "d", nil))

	refused(t, svc.Take(ctx, me, featureenum.MESSAGES, "a", nil), "Pro does")
	refused(t, svc.Need(ctx, me, featureenum.EXTENSION), "the browser extension")
	refused(t, svc.Room(ctx, me, featureenum.RESUMES, 1), "with Pro")
	ok(t, svc.Room(ctx, me, featureenum.RESUMES, 0))
}

func TestJobsOpenOnceAndStayOpen(t *testing.T) {
	tx, ctx := testutil.TxDB(t), t.Context()
	svc := plantest.With(tx, plantest.Only(featureenum.JOB_VIEWS, 1))
	me := testutil.CreateUser(t, tx, "opens@example.test").ID

	if err := svc.Show(ctx, me, featureenum.JOB_VIEWS, "a"); err == nil || err.Message != plan.MsgOpenFirst {
		t.Errorf("a locked job: %v", err)
	}
	for range 3 {
		ok(t, svc.Take(ctx, me, featureenum.JOB_VIEWS, "a", nil))
	}
	refused(t, svc.Take(ctx, me, featureenum.JOB_VIEWS, "b", nil), "refill")
	ok(t, svc.Take(ctx, me, featureenum.MATCH_VIEWS, "m", nil))
	opened, err := svc.Opened(ctx, me, featureenum.JOB_VIEWS, []string{"a", "b", "m"})
	ok(t, err)
	if !opened.Has("a") || opened.Has("b") || !opened.Has("m") {
		t.Error("want a and the opened match m open, b locked")
	}
	if matches, _ := svc.Opened(ctx, me, featureenum.MATCH_VIEWS, []string{"a"}); matches.Has("a") {
		t.Error("opening a job must not open its match")
	}

	// what is seen on a paid plan stays open after it
	paid := plantest.New(tx)
	plantest.Give(t, tx, me, planenum.PRO)
	ok(t, paid.Show(ctx, me, featureenum.JOB_VIEWS, "seen"))
	if _, err := paid.Set(ctx, "admin", me, plan.SetPlanRequest{}); err != nil {
		t.Fatal(err.Message)
	}
	opened, _ = paid.Opened(ctx, me, featureenum.JOB_VIEWS, []string{"seen", "new"})
	if !opened.Has("seen") || opened.Has("new") {
		t.Error("after the plan: want seen open, new locked")
	}
	if r, _ := paid.Get(ctx, me); r.Plan != planenum.FREE || r.Features[0].Used != 0 {
		t.Errorf("Free after a paid plan starts afresh: %+v", r)
	}
}

func TestDailyCeilingOnPaidPlans(t *testing.T) {
	tx, ctx := testutil.TxDB(t), t.Context()
	s := plantest.Settings()
	s.JobViewsPerDay = 2
	svc := plantest.With(tx, s)
	me := testutil.CreateUser(t, tx, "ceiling@example.test").ID
	plantest.Give(t, tx, me, planenum.PRO_PLUS)
	ok(t, svc.Show(ctx, me, featureenum.JOB_VIEWS, "a"))
	ok(t, svc.Show(ctx, me, featureenum.JOB_VIEWS, "b"))
	ok(t, svc.Show(ctx, me, featureenum.JOB_VIEWS, "a"))
	if err := svc.Show(ctx, me, featureenum.JOB_VIEWS, "c"); err == nil || err.Code != httperror.TOO_MANY_REQUESTS {
		t.Errorf("a third job: %v", err)
	}
}

func TestAdminsHaveEverythingUntilGivenAPlan(t *testing.T) {
	tx, ctx := testutil.TxDB(t), t.Context()
	svc := plantest.New(tx)
	admin := testutil.CreateUser(t, tx, "boss@example.test")
	if err := tx.Model(&admin).Update("role", roleenum.ADMIN).Error; err != nil {
		t.Fatal(err)
	}
	opened, err := svc.Opened(ctx, admin.ID, featureenum.JOB_VIEWS, []string{"x"})
	ok(t, err)
	a, _ := svc.Access(ctx, admin.ID)
	if !opened.Has("x") || !a.Everything || !a.All(featureenum.TAILORING) || a.Limit(featureenum.AI_REVIEWS) != 300 ||
		!a.Has(featureenum.EXTENSION) {
		t.Errorf("admin access %+v", a)
	}

	got, err := svc.Set(ctx, admin.ID, admin.ID, plan.SetPlanRequest{Plan: "FREE", Days: 1}) // to see what Free sees
	ok(t, err)
	if got.Everything || got.Plan != planenum.FREE {
		t.Errorf("previewing Free: %+v", got)
	}
	got, _ = svc.Set(ctx, admin.ID, admin.ID, plan.SetPlanRequest{})
	if !got.Everything {
		t.Errorf("ending the preview: %+v", got)
	}
	if _, err := svc.Set(ctx, admin.ID, admin.ID, plan.SetPlanRequest{Plan: "PRO", Days: 9999}); err == nil {
		t.Error("9999 days were accepted")
	}
	if _, err := svc.Set(ctx, admin.ID, "nobody", plan.SetPlanRequest{Plan: "PRO", Days: 1}); err == nil {
		t.Error("a plan was given to nobody")
	}
}

func TestMovingUpKeepsWhatWasUsed(t *testing.T) {
	tx, ctx := testutil.TxDB(t), t.Context()
	svc := plantest.New(tx)
	me := testutil.CreateUser(t, tx, "upgrade@example.test").ID
	plantest.Give(t, tx, me, planenum.PRO)
	ok(t, svc.Take(ctx, me, featureenum.TAILORING, "a", nil))
	if _, err := svc.Set(ctx, "admin", me, plan.SetPlanRequest{Plan: "PRO_PLUS", Days: 30}); err != nil {
		t.Fatal(err.Message)
	}
	if left, _ := svc.Left(ctx, me, featureenum.TAILORING, ""); left.Credits != 84 {
		t.Errorf("%d left after moving to Pro+, want 84", left.Credits)
	}
}

// TestTheLastCreditIsSpentOnce needs real connections side by side, so it writes for real and cleans up its user.
func TestTheLastCreditIsSpentOnce(t *testing.T) {
	db := testutil.BaseDB(t)
	me := entity.User{Email: "race-" + entity.NewID() + "@example.test", Role: roleenum.USER, Status: "ACTIVE"}
	if err := db.Create(&me).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Unscoped().Delete(&me) }) // its credits go with it

	svc := plantest.New(db)
	var took atomic.Int32
	var wg sync.WaitGroup
	for range 12 {
		wg.Go(func() {
			if svc.Take(t.Context(), me.ID, featureenum.TAILORING, entity.NewID(), nil) == nil {
				took.Add(1)
			}
		})
	}
	wg.Wait()
	if took.Load() != 3 {
		t.Errorf("%d credits spent at once, want 3", took.Load())
	}
}

func TestPeriods(t *testing.T) {
	tx, ctx := testutil.TxDB(t), t.Context()
	svc := plantest.New(tx)
	me := testutil.CreateUser(t, tx, "period@example.test").ID
	now := time.Now()
	start := now.Add(-40 * 24 * time.Hour)
	if err := tx.Exec(`INSERT INTO user_plans (id, user_id, plan, starts_at, ends_at) VALUES (?, ?, 'PRO', ?, ?)`,
		entity.NewID(), me, start, now.Add(20*24*time.Hour)).Error; err != nil {
		t.Fatal(err)
	}
	a, err := svc.Access(ctx, me)
	ok(t, err)
	if want := start.Add(30 * 24 * time.Hour); a.Since.Sub(want).Abs() > time.Second || a.RefillsAt.Sub(want) < 29*24*time.Hour {
		t.Errorf("second period since %v, refills %v", a.Since, a.RefillsAt)
	}
}
