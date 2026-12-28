package apply

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/go-rod/rod"
	"github.com/lib/pq"
	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/control"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/history"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/applicationoriginenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/attemptstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/controlstateenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/crawlstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/jobstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/manualreasonenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/manualstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/matchstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/questionstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/resumestateenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/applier"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/storage/storagetest"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/testutil"
)

// fakeApplier returns a fixed result and records what it was asked.
type fakeApplier struct {
	result    applier.ApplyResult
	err       error
	calls     int
	submits   []bool
	labels    []string
	canSubmit bool
}

func (f *fakeApplier) ATS() atsenum.ATS     { return atsenum.GREENHOUSE }
func (f *fakeApplier) SupportsSubmit() bool { return f.canSubmit }
func (f *fakeApplier) CanApply(job entity.Job, _ entity.Company) bool {
	return job.ATS == atsenum.GREENHOUSE
}

func (f *fakeApplier) FormURL(job entity.Job, _ entity.Company) string {
	return "https://form/" + job.ExternalId
}

func (f *fakeApplier) Apply(ctx context.Context, _ *rod.Page, in applier.ApplyInput) (applier.ApplyResult, error) {
	f.calls++
	f.submits = append(f.submits, in.Submit)

	// run the real mapper over the fields the fake form "has"
	res := in.Resolver.Resolve(ctx, []applier.Field{
		{Ref: "a", Label: "First Name", Kind: applier.KindText, Required: true},
		{Ref: "b", Label: "How did you hear about us?", Kind: applier.KindText, Required: true},
	})
	for _, v := range res.Values {
		f.labels = append(f.labels, v.Text)
	}

	return f.result, f.err
}

type fakePool struct{}

func (fakePool) Acquire(context.Context) (*rod.Page, func(), error) { return nil, func() {}, nil }
func (fakePool) Close()                                             {}

// fakeControls lets every user run; controls rows are real so NextApplyAt is stored.
type fakeControls struct {
	repo    repository.UserControlsRepository
	allowed bool
	paused  string
}

func (c *fakeControls) PauseWithReason(_ context.Context, _ string, reason string) httperror.AppError {
	c.paused = reason
	return nil
}

func (c *fakeControls) CanRun(context.Context, string) (control.CanRunResult, httperror.AppError) {
	return control.CanRunResult{Allowed: c.allowed, Reason: "test"}, nil
}

func (c *fakeControls) CheckSetup(context.Context, string) (string, httperror.AppError) {
	return "", nil
}

func (c *fakeControls) GetOrCreate(ctx context.Context, userId string) (entity.UserControls, httperror.AppError) {
	existing, err := c.repo.GetByUserId(ctx, userId, nil)
	if err != nil || existing != nil {
		return *existing, err
	}

	return c.repo.Save(ctx, entity.UserControls{
		UserId: userId, State: controlstateenum.RUNNING, DryRun: true, DailyLimit: 20, PerCompanyMonthlyLimit: 2, MaxPerHour: 5,
		ActiveHoursStart: "00:00", ActiveHoursEnd: "23:59", Timezone: "Asia/Kolkata",
	}, nil)
}

type fixture struct {
	svc      *applyService
	tx       *gorm.DB
	repo     repository.Repository
	q        *queue.RecordingQueue
	files    *storagetest.MemoryStorage
	form     *fakeApplier
	controls *fakeControls
	user     entity.User
	company  entity.Company
	match    entity.UserJobMatch
	job      entity.Job
}

func setup(t *testing.T) *fixture {
	t.Helper()

	tx := testutil.TxDB(t)
	repo := repository.NewRepository(tx)
	f := &fixture{
		tx: tx, repo: repo, q: &queue.RecordingQueue{}, files: storagetest.NewMemoryStorage(),
		form: &fakeApplier{result: applier.ApplyResult{
			Outcome: applier.OutcomeFilled, Filled: []applier.FilledField{{Label: "First Name", Value: "Asha"}},
			Screenshot: []byte("jpeg"),
		}},
		user: testutil.CreateUser(t, tx, "applier@example.test"),
	}
	f.controls = &fakeControls{repo: repo.UserControlsRepository, allowed: true}

	recorder := history.NewHistoryService(repo, nil, f.files, history.Settings{
		MaxExportRows: 100, StatsDays: 30, MaxNoteLength: 500,
		DefaultTimezone: "Asia/Kolkata",
	})
	f.svc = NewApplyService(repo, f.q, f.controls, applier.NewRegistryWith(f.form), fakePool{}, f.files, nil, recorder, nil, Settings{
		BotEnabled: true, MinGap: time.Minute, MaxGap: 3 * time.Minute, MaxAttempts: 3, StaleAfter: 20 * time.Minute, CompanyLimitWindow: 30 * 24 * time.Hour,
		AnswerMatchThreshold: 0.75, MaxQuestionLength: 500, MaxListItems: 100, UnsupportedPerTick: 5, ManualParkPerTick: 50, MaxNewAnswers: 50,
	}, 5000).(*applyService)

	name := "Asha Rao"
	must(t, tx.Create(&entity.Profile{
		UserId: f.user.ID, FullName: &name, Ethnicity: preferNotToSay, DisabilityStatus: preferNotToSay,
		VeteranStatus: preferNotToSay,
	}).Error)

	token := "applyco"
	f.company = entity.Company{
		Name: "ApplyCo", Slug: "applyco-" + entity.NewID(), CareersURL: "https://x", ATS: atsenum.GREENHOUSE,
		BoardToken: &token, IsActive: true, CrawlStatus: crawlstatusenum.OK,
	}
	must(t, tx.Create(&f.company).Error)

	resume := entity.Resume{
		UserId: f.user.ID, Name: "Backend", RoleTags: pq.StringArray{"Backend"}, Skills: pq.StringArray{"Go"},
		IsDefault: true, IsActive: true, State: resumestateenum.CONFIRMED,
	}
	must(t, tx.Create(&resume).Error)
	version := entity.ResumeVersion{
		ResumeId: resume.ID, UserId: f.user.ID, VersionNo: 1, StorageKey: "resumes/" + entity.NewID(),
		FileName: "Asha Rao.pdf", ContentType: "application/pdf", Sha256: strings.Repeat("a", 64), Status: "CONFIRMED", ExtractionStatus: "DONE",
	}
	must(t, tx.Create(&version).Error)
	must(t, f.files.Put(context.Background(), version.StorageKey, "application/pdf", testutil.MakePDF("Asha Rao")))

	f.job = f.addJob(t, atsenum.GREENHOUSE)
	f.match = f.addMatch(t, f.job, resume, version)

	return f
}

func (f *fixture) addJob(t *testing.T, ats atsenum.ATS) entity.Job {
	t.Helper()

	now := time.Now()
	job := entity.Job{
		CompanyId: f.company.ID, Source: ats, ExternalId: entity.NewID(), Title: "Backend Engineer", Locations: pq.StringArray{"Bengaluru"},
		PostedAt: &now, JdText: "Go", JdHash: strings.Repeat("b", 64), ApplyURL: "https://jobs/x", ATS: ats, DedupHash: entity.NewID(),
		Status: jobstatusenum.OPEN, FirstSeenAt: now, LastSeenAt: now,
	}
	must(t, f.tx.Create(&job).Error)

	return job
}

func (f *fixture) addMatch(t *testing.T, job entity.Job, resume entity.Resume, version entity.ResumeVersion) entity.UserJobMatch {
	t.Helper()

	match := entity.UserJobMatch{
		UserId: f.user.ID, JobId: job.ID, CompanyId: f.company.ID, SearchProfileId: "sp", ResumeId: resume.ID,
		ResumeVersionId: version.ID, Score: 80, ScoreBreakdown: entity.StringMap{}, Reason: "r", Tier: 1, Status: matchstatusenum.QUEUED,
		DedupHash: job.DedupHash, CtcSource: "UNKNOWN",
	}
	must(t, f.tx.Create(&match).Error)

	return match
}

func (f *fixture) run(t *testing.T, final bool) httperror.AppError {
	t.Helper()
	return f.svc.RunAttempt(context.Background(), AttemptRequest{UserId: f.user.ID, MatchId: f.match.ID, Final: final})
}

func (f *fixture) matchStatus(t *testing.T) matchstatusenum.MatchStatus {
	t.Helper()
	m, err := f.repo.UserJobMatchRepository.GetById(context.Background(), f.user.ID, f.match.ID, nil)
	if err != nil || m == nil {
		t.Fatalf("match: %v", err)
	}
	return m.Status
}

func (f *fixture) attempts(t *testing.T) []entity.ApplyAttempt {
	t.Helper()
	var attempts []entity.ApplyAttempt
	must(t, f.tx.Where("user_id = ?", f.user.ID).Order("created_at").Find(&attempts).Error)
	return attempts
}

func must(t *testing.T, err any) {
	t.Helper()
	switch e := err.(type) {
	case nil:
	case error:
		if e != nil {
			t.Fatal(e)
		}
	case httperror.AppError:
		if e != nil {
			t.Fatal(e.Message)
		}
	}
}

func TestDryRunFillsAndNeverSubmits(t *testing.T) {
	f := setup(t)

	// the user turned dry run off, but the server submit lock (APPLY_SUBMITENABLED) is still off
	controls, _ := f.controls.GetOrCreate(context.Background(), f.user.ID)
	controls.DryRun = false
	_, err := f.repo.UserControlsRepository.Save(context.Background(), controls, nil)
	must(t, err)

	must(t, f.run(t, false))

	if len(f.form.submits) != 1 || f.form.submits[0] {
		t.Fatalf("handler was asked to submit: %v", f.form.submits)
	}
	if got := f.matchStatus(t); got != matchstatusenum.DRY_RUN {
		t.Fatalf("match = %s, want DRY_RUN", got)
	}

	attempts := f.attempts(t)
	a := attempts[0]
	if a.Status != attemptstatusenum.DONE || !a.IsDryRun || a.ScreenshotKey == nil || !f.files.Has(*a.ScreenshotKey) {
		t.Fatalf("attempt = %+v", a)
	}
	if !strings.Contains(strings.Join(a.Notes, ";"), "APPLY_SUBMITENABLED") {
		t.Fatalf("notes should explain the submit lock: %v", a.Notes)
	}

	// recorded in history as a dry run, and counted toward the daily limit
	apps, total, err := f.repo.ApplicationRepository.List(context.Background(), repository.ApplicationFilter{UserId: f.user.ID, Limit: 5}, nil)
	must(t, err)
	if total != 1 || !apps[0].IsDryRun || apps[0].Origin != applicationoriginenum.AUTO || apps[0].JdSnapshot != "Go" ||
		apps[0].ScreenshotBeforeKey == nil || apps[0].ResumeName != "Backend" {
		t.Fatalf("history = %+v", apps)
	}

	n, err := history.NewUsageCounter(f.repo.ApplicationRepository).CountApplicationsTotal(context.Background(), f.user.ID)
	must(t, err)
	if n != 1 {
		t.Fatalf("usage = %d", n)
	}

	// the next application is scheduled after the attempt
	if kinds := f.q.Kinds(); len(kinds) != 0 {
		t.Fatalf("nothing else is queued, got %v", kinds)
	}

	// running it again does nothing: the match is no longer QUEUED
	must(t, f.run(t, false))
	if f.form.calls != 1 {
		t.Fatalf("form filled %d times", f.form.calls)
	}
}

func TestNeedsInputThenAnswerRequeues(t *testing.T) {
	f := setup(t)
	f.form.result = applier.ApplyResult{Outcome: applier.OutcomeNeedsInput, Missing: []applier.Field{
		{Ref: "b", Label: "How did you hear about ApplyCo?", Kind: applier.KindSelect, Options: []string{"LinkedIn", "Referral"}, Required: true},
	}}

	must(t, f.run(t, false))

	if got := f.matchStatus(t); got != matchstatusenum.NEEDS_INPUT {
		t.Fatalf("match = %s", got)
	}

	questions, err := f.svc.ListQuestions(context.Background(), f.user.ID, ListQuestionsRequest{})
	must(t, err)
	if len(questions) != 1 || questions[0].Label != "How did you hear about ApplyCo?" {
		t.Fatalf("questions = %+v", questions)
	}

	queueList, err := f.svc.ListManual(context.Background(), f.user.ID, ListManualRequest{})
	must(t, err)
	if queueList.PendingCount != 1 || queueList.Items[0].Reason != manualreasonenum.NEEDS_INPUT {
		t.Fatalf("queue = %+v", queueList)
	}

	if _, err := f.svc.AnswerQuestion(context.Background(), f.user.ID, questions[0].Id, AnswerQuestionRequest{Value: "Facebook"}); err == nil {
		t.Fatal("an answer outside the options must be refused")
	}

	resp, err := f.svc.AnswerQuestion(context.Background(), f.user.ID, questions[0].Id, AnswerQuestionRequest{Value: "linkedin"})
	must(t, err)
	if resp.Requeued != 1 || resp.Question.Status != questionstatusenum.ANSWERED {
		t.Fatalf("answer = %+v", resp)
	}
	if got := f.matchStatus(t); got != matchstatusenum.QUEUED {
		t.Fatalf("match = %s, want QUEUED", got)
	}

	answer, err := f.repo.AnswerRepository.GetByKey(context.Background(), f.user.ID, *resp.Question.AnswerKey, nil)
	must(t, err)
	if answer == nil || answer.Value != "LinkedIn" || answer.Question != "How did you hear about this company?" {
		t.Fatalf("answer bank = %+v", answer)
	}

	// the saved answer is used on the next form ("How did you hear about us?")
	f.form.result, f.form.labels = applier.ApplyResult{Outcome: applier.OutcomeFilled}, nil
	must(t, f.run(t, false))
	if strings.Join(f.form.labels, ",") != "Asha,LinkedIn" && strings.Join(f.form.labels, ",") != "LinkedIn,Asha" {
		t.Fatalf("second run filled %v", f.form.labels)
	}

	// the bot finished the form, so its item leaves the list as done by the bot
	if items := f.items(t); len(items) != 1 || items[0].Status != manualstatusenum.BOT_DONE || items[0].ResolvedAt == nil {
		t.Fatalf("item after the finished retry = %+v", items)
	}
}

func TestFailedRetryGoesBackToTheList(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	f.form.result = applier.ApplyResult{Outcome: applier.OutcomeNeedsInput, Missing: []applier.Field{
		{Ref: "q", Label: "Notice period?", Kind: applier.KindText, Required: true},
	}}
	must(t, f.run(t, false))

	questions, err := f.svc.ListQuestions(ctx, f.user.ID, ListQuestionsRequest{})
	must(t, err)
	_, err = f.svc.AnswerQuestion(ctx, f.user.ID, questions[0].Id, AnswerQuestionRequest{Value: "30 days"})
	must(t, err)
	if items := f.items(t); items[0].Status != manualstatusenum.REQUEUED {
		t.Fatalf("answered item = %s, want REQUEUED", items[0].Status)
	}

	f.form.err = errors.New("navigation timeout")
	must(t, f.run(t, true))

	items := f.items(t)
	if len(items) != 1 || items[0].Status != manualstatusenum.PENDING || items[0].ResolvedAt != nil ||
		!strings.Contains(items[0].Detail, "navigation timeout") {
		t.Fatalf("item after the failed retry = %+v", items)
	}
}

func TestCaptchaGoesToQueueAndCanBeCompleted(t *testing.T) {
	f := setup(t)
	f.form.result = applier.ApplyResult{
		Outcome: applier.OutcomeCaptcha, Screenshot: []byte("shot"),
		Filled: []applier.FilledField{{Label: "Email", Value: "a@x.test", Source: SourceProfile}},
	}

	must(t, f.run(t, false))

	if got := f.matchStatus(t); got != matchstatusenum.BLOCKED {
		t.Fatalf("match = %s", got)
	}

	list, err := f.svc.ListManual(context.Background(), f.user.ID, ListManualRequest{Status: "PENDING"})
	must(t, err)
	item := list.Items[0]
	if item.Reason != manualreasonenum.CAPTCHA || !item.HasScreenshot || len(item.Answers) != 1 || item.Job.Company != "ApplyCo" {
		t.Fatalf("item = %+v", item)
	}

	shot, err := f.svc.GetScreenshot(context.Background(), f.user.ID, item.Id)
	must(t, err)
	_ = shot.Body.Close()

	done, err := f.svc.MarkManualApplied(context.Background(), f.user.ID, item.Id)
	must(t, err)
	if done.Status != manualstatusenum.APPLIED || f.matchStatus(t) != matchstatusenum.APPLIED {
		t.Fatalf("complete = %+v, match %s", done, f.matchStatus(t))
	}

	apps, _, err := f.repo.ApplicationRepository.List(context.Background(), repository.ApplicationFilter{UserId: f.user.ID, Limit: 5}, nil)
	must(t, err)
	if len(apps) != 1 || apps[0].IsDryRun || apps[0].Origin != applicationoriginenum.MANUAL || len(apps[0].Answers) != 1 {
		t.Fatalf("manual application = %+v", apps)
	}

	if _, err := f.svc.SkipManualItem(context.Background(), f.user.ID, item.Id); err == nil || err.Code != httperror.CONFLICT {
		t.Fatalf("closing twice should conflict, got %v", err)
	}
}

func TestPageErrorRetriesThenFails(t *testing.T) {
	f := setup(t)
	f.form.err = errors.New("navigation timeout")

	if err := f.run(t, false); err == nil {
		t.Fatal("a non-final page error should return an error so River retries")
	}
	if got := f.matchStatus(t); got != matchstatusenum.QUEUED {
		t.Fatalf("after a retryable error match = %s, want QUEUED", got)
	}

	must(t, f.run(t, true))
	if got := f.matchStatus(t); got != matchstatusenum.FAILED {
		t.Fatalf("after the last try match = %s, want FAILED", got)
	}

	attempts := f.attempts(t)
	if len(attempts) != 2 || attempts[1].Status != attemptstatusenum.FAILED || attempts[1].Error == nil {
		t.Fatalf("attempts = %+v", attempts)
	}
}

func TestRunningAttemptIsNotStartedTwice(t *testing.T) {
	f := setup(t)

	must(t, f.tx.Create(&entity.ApplyAttempt{
		UserId: f.user.ID, MatchId: f.match.ID, JobId: f.job.ID, CompanyId: f.company.ID,
		ResumeVersionId: f.match.ResumeVersionId, ATS: atsenum.GREENHOUSE, Status: attemptstatusenum.STARTED, FormURL: "x",
		Answers: entity.FilledAnswers{}, StartedAt: time.Now(),
	}).Error)

	must(t, f.run(t, false))

	if f.form.calls != 0 || f.matchStatus(t) != matchstatusenum.QUEUED {
		t.Fatalf("calls %d, match %s", f.form.calls, f.matchStatus(t))
	}
}

func TestStaleAttemptIsInterrupted(t *testing.T) {
	f := setup(t)

	must(t, f.tx.Model(&entity.UserJobMatch{}).Where("id = ?", f.match.ID).Update("status", matchstatusenum.APPLYING).Error)
	must(t, f.tx.Create(&entity.ApplyAttempt{
		UserId: f.user.ID, MatchId: f.match.ID, JobId: f.job.ID, CompanyId: f.company.ID,
		ResumeVersionId: f.match.ResumeVersionId, ATS: atsenum.GREENHOUSE, Status: attemptstatusenum.STARTED, FormURL: "x",
		Answers: entity.FilledAnswers{}, StartedAt: time.Now().Add(-time.Hour),
	}).Error)

	must(t, f.svc.recoverStale(context.Background()))

	if got := f.matchStatus(t); got != matchstatusenum.BLOCKED {
		t.Fatalf("match = %s", got)
	}
	if a := f.attempts(t); a[0].Status != attemptstatusenum.INTERRUPTED {
		t.Fatalf("attempt = %s", a[0].Status)
	}

	list, err := f.svc.ListManual(context.Background(), f.user.ID, ListManualRequest{Reason: "INTERRUPTED"})
	must(t, err)
	if list.Total != 1 {
		t.Fatalf("queue = %+v", list)
	}
}

func TestScheduleNextPacesAndParksUnsupported(t *testing.T) {
	f := setup(t)

	// an Ashby job ranks first but can't be automated: it goes to the queue for a manual apply
	ashby := f.addJob(t, atsenum.ASHBY)
	var resume entity.Resume
	var version entity.ResumeVersion
	must(t, f.tx.Where("user_id = ?", f.user.ID).First(&resume).Error)
	must(t, f.tx.Where("user_id = ?", f.user.ID).First(&version).Error)
	ashbyMatch := f.addMatch(t, ashby, resume, version)
	must(t, f.tx.Model(&ashbyMatch).Update("score", 99).Error)

	must(t, f.svc.ScheduleNext(context.Background(), f.user.ID))

	if len(f.q.Jobs) != 1 {
		t.Fatalf("queued %v", f.q.Kinds())
	}
	args, ok := f.q.Jobs[0].(queue.ApplyJobArgs)
	if !ok || args.MatchId != f.match.ID {
		t.Fatalf("queued %+v, want the Greenhouse match", f.q.Jobs[0])
	}

	m, err := f.repo.UserJobMatchRepository.GetById(context.Background(), f.user.ID, ashbyMatch.ID, nil)
	must(t, err)
	if m.Status != matchstatusenum.BLOCKED {
		t.Fatalf("ashby match = %s, want BLOCKED", m.Status)
	}

	controls, err := f.repo.UserControlsRepository.GetByUserId(context.Background(), f.user.ID, nil)
	must(t, err)
	if controls.NextApplyAt == nil || time.Until(*controls.NextApplyAt) < 50*time.Second {
		t.Fatalf("next apply at %v, want a 1-3 minute gap", controls.NextApplyAt)
	}

	// already scheduled: a second pass adds nothing
	must(t, f.svc.ScheduleNext(context.Background(), f.user.ID))
	if len(f.q.Jobs) != 1 {
		t.Fatalf("scheduled twice: %v", f.q.Kinds())
	}

	// paused (CanRun says no): nothing is scheduled
	controls.NextApplyAt = nil
	_, err = f.repo.UserControlsRepository.Save(context.Background(), *controls, nil)
	must(t, err)
	f.controls.allowed = false
	must(t, f.svc.ScheduleNext(context.Background(), f.user.ID))
	if len(f.q.Jobs) != 1 {
		t.Fatalf("scheduled while not allowed: %v", f.q.Kinds())
	}
}

func TestExtensionCompleteSavesAnswers(t *testing.T) {
	f := setup(t)
	f.form.result = applier.ApplyResult{Outcome: applier.OutcomeNeedsInput, Missing: []applier.Field{
		{Ref: "b", Label: "Why ApplyCo?", Kind: applier.KindTextarea, Required: true},
	}}
	must(t, f.run(t, false))

	list, err := f.svc.ListManual(context.Background(), f.user.ID, ListManualRequest{Status: "PENDING"})
	must(t, err)
	id := list.Items[0].Id

	fill, err := f.svc.FillData(context.Background(), f.user.ID, id)
	must(t, err)
	if fill.Profile["full_name"] != "Asha Rao" || fill.Profile["first_name"] != "Asha" || fill.ResumeName != "Asha Rao.pdf" ||
		fill.ResumeURL != "/api/v1/extension/queue/"+id+"/resume" {
		t.Fatalf("fill data = %+v", fill)
	}

	resume, err := f.svc.ResumeFile(context.Background(), f.user.ID, id)
	must(t, err)
	_ = resume.Body.Close()

	_, err = f.svc.CompleteFromExtension(context.Background(), f.user.ID, id, ExtensionCompleteRequest{
		Answers: []ExtensionAnswer{{Question: "Why ApplyCo?", Value: "Great payments team"}},
	})
	must(t, err)

	answers, err := f.repo.AnswerRepository.GetAllByUserId(context.Background(), f.user.ID, nil)
	must(t, err)
	if len(answers) != 1 || answers[0].Question != "Why this company?" || answers[0].Value != "Great payments team" {
		t.Fatalf("answer bank = %+v", answers)
	}

	questions, err := f.svc.ListQuestions(context.Background(), f.user.ID, ListQuestionsRequest{Status: "PENDING"})
	must(t, err)
	if len(questions) != 0 {
		t.Fatalf("the question should be answered now: %+v", questions)
	}

	apps, _, err := f.repo.ApplicationRepository.List(context.Background(), repository.ApplicationFilter{UserId: f.user.ID, Limit: 5}, nil)
	must(t, err)
	if len(apps) != 1 || apps[0].Origin != applicationoriginenum.EXTENSION {
		t.Fatalf("history = %+v", apps)
	}
}
