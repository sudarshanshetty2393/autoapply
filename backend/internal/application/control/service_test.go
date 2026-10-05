package control

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/lib/pq"
	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/controlstateenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/resumestateenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/testutil"
)

type fakeUsage struct{ today, hour, total int64 }

// CountApplicationsSince answers the "since local midnight" query with today's count
// and the rolling one-hour query with this hour's count.
func (f *fakeUsage) CountApplicationsSince(_ context.Context, _ string, since time.Time) (int64, httperror.AppError) {
	ist, _ := time.LoadLocation("Asia/Kolkata")
	if local := since.In(ist); local.Hour() == 0 && local.Minute() == 0 {
		return f.today, nil
	}
	return f.hour, nil
}

func (f *fakeUsage) CountApplicationsTotal(context.Context, string) (int64, httperror.AppError) {
	return f.total, nil
}

type fakeCanceller struct{ calls int }

func (f *fakeCanceller) CancelQueued(context.Context, string, *gorm.DB) (int64, httperror.AppError) {
	f.calls++
	return 3, nil
}

type env struct {
	svc       *controlService
	tx        *gorm.DB
	user      entity.User
	usage     *fakeUsage
	canceller *fakeCanceller
}

func newEnv(t *testing.T) *env {
	t.Helper()

	tx := testutil.TxDB(t)
	repo := repository.NewRepository(tx)
	e := &env{tx: tx, user: testutil.CreateUser(t, tx, "controls@example.test"), usage: &fakeUsage{}, canceller: &fakeCanceller{}}

	e.svc = NewControlService(repo.UserControlsRepository, repo.ResumeRepository, repo.ProfileRepository, repo.Transactor,
		e.usage, e.canceller, Settings{
			DefaultDryRun: true, DefaultDailyLimit: 20, DefaultPerCompanyMonthlyLimit: 5, DefaultMaxPerHour: 6,
			DefaultActiveHoursStart: "09:00", DefaultActiveHoursEnd: "21:00",
			DefaultTimezone: "Asia/Kolkata", MaxDailyLimit: 50, MaxPerHourLimit: 15, MaxPerCompanyMonthlyLimit: 20,
		}).(*controlService)

	// 12:00 IST, inside the default active hours
	e.svc.now = func() time.Time { return time.Date(2026, 10, 5, 6, 30, 0, 0, time.UTC) }

	return e
}

func (e *env) completeSetup(t *testing.T) {
	t.Helper()

	name, email, phone := "Test", "t@example.test", "9876543210"
	e.tx.Create(&entity.Profile{
		UserId: e.user.ID, FullName: &name, ContactEmail: &email, PhoneNumber: &phone,
		Ethnicity: "PREFER_NOT_TO_SAY", DisabilityStatus: "PREFER_NOT_TO_SAY", VeteranStatus: "PREFER_NOT_TO_SAY",
	})
	e.tx.Create(&entity.Resume{
		UserId: e.user.ID, Name: "Backend", State: resumestateenum.CONFIRMED, IsActive: true,
		IsDefault: true, Skills: pq.StringArray{"Java"}, RoleTags: pq.StringArray{},
	})
}

func TestDefaultsAndStartNeedsSetup(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()

	got, err := e.svc.GetControls(ctx, e.user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.State != controlstateenum.STOPPED || !got.DryRun || got.DailyLimit != 20 || got.Timezone != "Asia/Kolkata" || got.CanRun.Allowed {
		t.Errorf("defaults = %+v", got)
	}

	_, err = e.svc.Start(ctx, e.user.ID)
	if err == nil || err.Code != httperror.CONFLICT || !strings.Contains(err.Message, "resume") {
		t.Fatalf("start without setup = %+v", err)
	}

	e.completeSetup(t)

	// 23:30 IST is outside the default 09:00–21:00: refused until the hours change
	day := e.svc.now
	e.svc.now = func() time.Time { return time.Date(2026, 10, 5, 18, 0, 0, 0, time.UTC) }
	_, err = e.svc.Start(ctx, e.user.ID)
	if err == nil || err.Code != httperror.CONFLICT || !strings.Contains(err.Message, "it's 23:30, outside your active hours 09:00–21:00") {
		t.Fatalf("start outside hours = %+v", err)
	}
	if got, _ := e.svc.GetControls(ctx, e.user.ID); got.InActiveHours || got.State != controlstateenum.STOPPED {
		t.Errorf("outside hours: inActiveHours=%t state=%s", got.InActiveHours, got.State)
	}
	e.svc.now = day

	started, err := e.svc.Start(ctx, e.user.ID)
	if err != nil || started.State != controlstateenum.RUNNING || !started.CanRun.Allowed || !started.InActiveHours {
		t.Fatalf("start = %+v %+v", started, err)
	}
}

func TestCanRunRules(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.completeSetup(t)
	_, _ = e.svc.Start(ctx, e.user.ID)

	e.usage.today = 20
	if r, _ := e.svc.CanRun(ctx, e.user.ID); r.Allowed || !strings.Contains(r.Reason, "daily limit") {
		t.Errorf("daily limit: %+v", r)
	}

	e.usage.today, e.usage.hour = 3, 6
	if r, _ := e.svc.CanRun(ctx, e.user.ID); r.Allowed || !strings.Contains(r.Reason, "hourly limit") {
		t.Errorf("hourly limit: %+v", r)
	}

	e.usage.hour = 0
	e.svc.now = func() time.Time { return time.Date(2026, 10, 5, 18, 0, 0, 0, time.UTC) } // 23:30 IST
	if r, _ := e.svc.CanRun(ctx, e.user.ID); r.Allowed || !strings.Contains(r.Reason, "outside active hours") {
		t.Errorf("active hours: %+v", r)
	}

	overnight := "22:00"
	early := "02:00"
	_, _ = e.svc.UpdateControls(ctx, e.user.ID, UpdateControlsRequest{ActiveHoursStart: &overnight, ActiveHoursEnd: &early})
	if r, _ := e.svc.CanRun(ctx, e.user.ID); !r.Allowed {
		t.Errorf("overnight window should allow 23:30: %+v", r)
	}

	limit := 10
	_, _ = e.svc.UpdateControls(ctx, e.user.ID, UpdateControlsRequest{AutoStopAfterTotal: &limit})
	e.usage.total = 10
	if r, _ := e.svc.CanRun(ctx, e.user.ID); r.Allowed || !strings.Contains(r.Reason, "auto-stopped after 10") {
		t.Errorf("auto-stop: %+v", r)
	}

	after, _ := e.svc.GetControls(ctx, e.user.ID)
	if after.State != controlstateenum.STOPPED || e.canceller.calls != 1 {
		t.Errorf("auto-stop should stop and cancel the queue: %s calls=%d", after.State, e.canceller.calls)
	}
}

func TestPauseUntilResumesByItself(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.completeSetup(t)

	until := "2026-10-06"
	paused, err := e.svc.Pause(ctx, e.user.ID, PauseRequest{Until: &until})
	if err != nil || paused.State != controlstateenum.PAUSED || !strings.Contains(paused.CanRun.Reason, "paused until 2026-10-06 00:00") {
		t.Fatalf("pause = %+v %+v", paused, err)
	}

	e.svc.now = func() time.Time { return time.Date(2026, 10, 6, 6, 30, 0, 0, time.UTC) }
	if r, _ := e.svc.CanRun(ctx, e.user.ID); !r.Allowed {
		t.Errorf("pause should have ended: %+v", r)
	}

	got, _ := e.svc.GetControls(ctx, e.user.ID)
	if got.State != controlstateenum.RUNNING || got.PauseUntil != nil {
		t.Errorf("state after pause end = %s", got.State)
	}

	past := "2020-01-01"
	if _, err := e.svc.Pause(ctx, e.user.ID, PauseRequest{Until: &past}); err == nil || err.Code != httperror.BAD_REQUEST {
		t.Errorf("past pause = %+v", err)
	}
}

func TestStopCancelsQueueAndValidation(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()

	stopped, err := e.svc.Stop(ctx, e.user.ID)
	if err != nil || stopped.State != controlstateenum.STOPPED || e.canceller.calls != 1 || *stopped.StateReason != ReasonStoppedByUser {
		t.Fatalf("stop = %+v %+v", stopped, err)
	}

	tooMany, badHour, badTz := 500, "9am", "Mars/Base"
	for _, req := range []UpdateControlsRequest{{DailyLimit: &tooMany}, {ActiveHoursStart: &badHour}, {Timezone: &badTz}} {
		if _, err := e.svc.UpdateControls(ctx, e.user.ID, req); err == nil || err.Code != httperror.BAD_REQUEST {
			t.Errorf("update %+v = %+v, want 400", req, err)
		}
	}
}
