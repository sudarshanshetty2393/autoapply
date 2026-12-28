package notification

import (
	"context"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/plan/plantest"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/attemptstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/controlstateenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/manualreasonenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/manualstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/notificationstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/telegram"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/testutil"
)

type sent struct {
	chat int64
	text string
}

type fakeTelegram struct {
	mu   sync.Mutex
	sent []sent
	err  error
}

func (f *fakeTelegram) IsConfigured() bool  { return true }
func (f *fakeTelegram) BotUsername() string { return "AutoApplyTestBot" }
func (f *fakeTelegram) GetUpdates(context.Context, int64) ([]telegram.Update, error) {
	return nil, nil
}

func (f *fakeTelegram) SendMessage(_ context.Context, chat int64, text string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return f.err
	}
	f.sent = append(f.sent, sent{chat, text})
	return nil
}

func (f *fakeTelegram) last() sent {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.sent) == 0 {
		return sent{}
	}
	return f.sent[len(f.sent)-1]
}

func must(t *testing.T, err httperror.AppError) {
	t.Helper()
	if err != nil {
		t.Fatal(err.Message)
	}
}

func TestLinkAlertsAndSummary(t *testing.T) {
	tx := testutil.TxDB(t)
	repo := repository.NewRepository(tx)
	q := &queue.RecordingQueue{}
	tg := &fakeTelegram{}
	ctx := context.Background()
	user := testutil.CreateUser(t, tx, "notify@example.test")

	svc := NewNotificationService(repo, q, tg, plantest.New(tx), Settings{
		BotEnabled: true, LinkCodeTTL: 10 * time.Minute, SendMaxAttempts: 5, DefaultDailySummary: true, DefaultSummaryHour: 21,
		DefaultOnQueue: true, DefaultOnFailure: true, DefaultTimezone: "Asia/Kolkata",
	}).(*notificationService)

	link, err := svc.StartTelegramLink(ctx, user.ID)
	must(t, err)
	parsed, _ := url.Parse(link.URL)
	code := parsed.Query().Get("start")
	if !strings.HasPrefix(link.URL, "https://t.me/AutoApplyTestBot?start=") || len(code) < 20 {
		t.Fatalf("link = %s", link.URL)
	}

	must(t, svc.HandleTelegramMessage(ctx, 4242, "asha", "/start wrong-code"))
	if tg.last().text != textLinkExpired {
		t.Fatalf("wrong code reply = %q", tg.last().text)
	}

	must(t, svc.HandleTelegramMessage(ctx, 4242, "asha", "/start "+code))
	settings, err := svc.GetSettings(ctx, user.ID)
	must(t, err)
	if !settings.TelegramLinked || *settings.TelegramUsername != "asha" || tg.last().text != textLinked {
		t.Fatalf("settings = %+v, reply %q", settings, tg.last().text)
	}

	// the code works once
	must(t, svc.HandleTelegramMessage(ctx, 999, "eve", "/start "+code))
	if tg.last().chat != 999 || tg.last().text != textLinkExpired {
		t.Fatalf("reused code reply = %+v", tg.last())
	}

	// a queue item alert names the job and lists open questions
	token := "nco"
	company := entity.Company{Name: "NotifyCo", Slug: "nco-" + entity.NewID(), CareersURL: "x", ATS: "LEVER", BoardToken: &token, IsActive: true, CrawlStatus: "OK"}
	if e := tx.Create(&company).Error; e != nil {
		t.Fatal(e)
	}
	question := entity.UnansweredQuestion{UserId: user.ID, QuestionKey: "pronouns", Label: "Pronouns", FieldKind: "select", Status: "OPEN", Occurrences: 1}
	if e := tx.Create(&question).Error; e != nil {
		t.Fatal(e)
	}

	attempt := entity.ApplyAttempt{
		BaseModel: entity.BaseModel{ID: "a1"}, UserId: user.ID, JobId: "missing", CompanyId: company.ID,
		Status: attemptstatusenum.NEEDS_INPUT,
	}
	item := &entity.ManualApplyItem{
		UserId: user.ID, Reason: manualreasonenum.NEEDS_INPUT, Detail: "Answer the questions.",
		Status: manualstatusenum.PENDING, QuestionIds: []string{question.ID},
	}
	must(t, svc.AttemptFinished(ctx, attempt, item))

	if len(q.Jobs) != 1 {
		t.Fatalf("queued %v", q.Kinds())
	}
	id := q.Jobs[0].(queue.NotifyArgs).NotificationId

	retry, err := svc.Send(ctx, id, false)
	must(t, err)
	if retry != 0 || tg.last().chat != 4242 || !strings.Contains(tg.last().text, "NotifyCo") || !strings.Contains(tg.last().text, "• Pronouns") {
		t.Fatalf("sent %+v", tg.last())
	}

	n, err := repo.NotificationRepository.GetById(ctx, id, nil)
	must(t, err)
	if n.Status != notificationstatusenum.SENT || n.SentAt == nil {
		t.Fatalf("notification = %+v", n)
	}

	// Telegram rate limit: the job is told to wait
	attempt.Status, attempt.Error = attemptstatusenum.FAILED, strPtr("timeout")
	must(t, svc.AttemptFinished(ctx, attempt, nil))
	tg.err = &telegram.Error{Status: 429, Message: "slow down", RetryAfter: 7 * time.Second}
	retry, err = svc.Send(ctx, q.Jobs[1].(queue.NotifyArgs).NotificationId, false)
	must(t, err)
	if retry != 7*time.Second {
		t.Fatalf("retry after %s", retry)
	}
	tg.err = nil

	// dry-run DONE: OnApplied is off by default, so no alert
	attempt.Status = attemptstatusenum.DONE
	must(t, svc.AttemptFinished(ctx, attempt, nil))
	if len(q.Jobs) != 2 {
		t.Fatalf("applied alerts are off by default: %v", q.Kinds())
	}

	// daily summary goes once, after the summary hour
	_, err = repo.UserControlsRepository.Save(ctx, entity.UserControls{
		UserId: user.ID, State: controlstateenum.PAUSED, Timezone: "Asia/Kolkata",
		ActiveHoursStart: "09:00", ActiveHoursEnd: "21:00", DailyLimit: 1, PerCompanyMonthlyLimit: 1, MaxPerHour: 1,
	}, nil)
	must(t, err)

	ist, _ := time.LoadLocation("Asia/Kolkata")
	// other linked users in the shared test database get their own summaries; count only ours
	summaries := func() []string {
		var ids []string
		for _, j := range q.Jobs {
			n, err := repo.NotificationRepository.GetById(ctx, j.(queue.NotifyArgs).NotificationId, nil)
			must(t, err)
			if n.UserId == user.ID && n.Kind == "SUMMARY" {
				ids = append(ids, n.ID)
			}
		}
		return ids
	}

	svc.now = func() time.Time { return time.Date(2026, 10, 3, 20, 0, 0, 0, ist) }
	must(t, svc.SendDailySummaries(ctx))
	if len(summaries()) != 0 {
		t.Fatal("no summary before 21:00")
	}

	svc.now = func() time.Time { return time.Date(2026, 10, 3, 21, 5, 0, 0, ist) }
	must(t, svc.SendDailySummaries(ctx))
	must(t, svc.SendDailySummaries(ctx))
	ours := summaries()
	if len(ours) != 1 {
		t.Fatalf("one summary a day, got %d", len(ours))
	}

	summary, err := repo.NotificationRepository.GetById(ctx, ours[0], nil)
	must(t, err)
	if !strings.Contains(summary.Text, "1 open questions") || !strings.Contains(summary.Text, "Applying is paused") {
		t.Fatalf("summary = %q", summary.Text)
	}

	must(t, svc.HandleTelegramMessage(ctx, 4242, "asha", "/stop"))
	settings, err = svc.GetSettings(ctx, user.ID)
	must(t, err)
	if settings.TelegramLinked {
		t.Fatal("/stop should unlink")
	}
}

func strPtr(s string) *string { return &s }
