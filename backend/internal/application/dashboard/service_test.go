package dashboard

import (
	"context"
	"testing"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/plan/plantest"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/control"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/testutil"
)

func TestDashboardForNewUser(t *testing.T) {
	tx := testutil.TxDB(t)
	repo := repository.NewRepository(tx)
	user := testutil.CreateUser(t, tx, "dash@example.test")

	controls := control.NewControlService(repo.UserControlsRepository, repo.ResumeRepository, repo.ProfileRepository, repo.Transactor,
		nil, nil, control.Settings{
			DefaultDryRun: true, DefaultDailyLimit: 20, DefaultPerCompanyMonthlyLimit: 5, DefaultMaxPerHour: 6,
			DefaultActiveHoursStart: "09:00", DefaultActiveHoursEnd: "21:00", DefaultTimezone: "Asia/Kolkata",
			MaxDailyLimit: 50, MaxPerHourLimit: 15, MaxPerCompanyMonthlyLimit: 20,
		})
	svc := NewDashboardService(repo, controls, plantest.New(tx), Settings{ChartDays: 14, ListItems: 5, DefaultTimezone: "Asia/Kolkata"}).(*dashboardService)
	svc.now = func() time.Time { return time.Date(2026, 10, 3, 12, 0, 0, 0, time.UTC) }

	got, err := svc.Get(context.Background(), user.ID)
	if err != nil {
		t.Fatal(err.Message)
	}

	if !got.Controls.DryRun || got.Controls.State == "" {
		t.Fatalf("controls = %+v", got.Controls)
	}
	if len(got.Days) != 14 || got.Days[13].Date != "2026-10-03" || got.Days[0].Date != "2026-09-20" {
		t.Fatalf("days = %v … %v", got.Days[0], got.Days[len(got.Days)-1])
	}
	if got.Waiting != (Waiting{}) || got.Today != (Today{}) || len(got.Review) != 0 || len(got.Recent) != 0 {
		t.Fatalf("a new user has nothing waiting: %+v %+v", got.Waiting, got.Today)
	}
}
