package apply

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/applicationoriginenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/applymodereasonenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/companyapplymodeenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/controlstateenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/crawlstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/manualreasonenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/manualstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/matchstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/applier"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
)

// fakeNotifier records company switches; attempt alerts are ignored.
type fakeNotifier struct {
	switched []string
	told     [][]string
	paused   []string
}

func (n *fakeNotifier) LiveApplyingPaused(_ context.Context, userId string, reason string) httperror.AppError {
	n.paused = append(n.paused, userId+": "+reason)
	return nil
}

func (n *fakeNotifier) AttemptFinished(context.Context, entity.ApplyAttempt, *entity.ManualApplyItem) httperror.AppError {
	return nil
}

func (n *fakeNotifier) CompanySwitchedToManual(_ context.Context, userIds []string, c entity.Company) httperror.AppError {
	n.switched = append(n.switched, c.ID)
	n.told = append(n.told, userIds)
	return nil
}

// otherMatch adds a queued match for a new job with the given tier and score.
func (f *fixture) otherMatch(t *testing.T, tier int, score float64) (entity.Job, entity.UserJobMatch) {
	t.Helper()

	job := f.addJob(t, atsenum.GREENHOUSE)
	m := f.match
	m.ID, m.JobId, m.DedupHash, m.Tier, m.Score = "", job.ID, job.DedupHash, tier, score
	must(t, f.tx.Create(&m).Error)

	return job, m
}

// companyMatch adds a company on the given board and a queued match for one of its jobs.
func (f *fixture) companyMatch(t *testing.T, ats atsenum.ATS) (entity.Company, entity.UserJobMatch) {
	t.Helper()

	token := entity.NewID()
	company := entity.Company{
		Name: "Co " + token, Slug: "co-" + token, CareersURL: "https://x", ATS: ats, BoardToken: &token, IsActive: true,
		CrawlStatus: crawlstatusenum.OK,
	}
	must(t, f.tx.Create(&company).Error)

	job := f.addJob(t, ats)
	must(t, f.tx.Model(&job).Update("company_id", company.ID).Error)

	m := f.match
	m.ID, m.JobId, m.CompanyId, m.DedupHash = "", job.ID, company.ID, job.DedupHash
	must(t, f.tx.Create(&m).Error)

	return company, m
}

func (f *fixture) items(t *testing.T) []entity.ManualApplyItem {
	t.Helper()
	var items []entity.ManualApplyItem
	must(t, f.tx.Where("user_id = ?", f.user.ID).Find(&items).Error)
	return items
}

func TestManualCompanyGoesToTheListWithoutOpeningItsForm(t *testing.T) {
	f := setup(t)
	ctx := context.Background()

	reason := applymodereasonenum.SET_BY_ADMIN
	must(t, f.repo.CompanyRepository.SetApplyMode(ctx, f.company.ID, companyapplymodeenum.MANUAL, &reason, nil))

	must(t, f.svc.ScheduleNext(ctx, f.user.ID))

	if f.form.calls != 0 || slices.Contains(f.q.Kinds(), queue.KindApplyJob) {
		t.Fatalf("a MANUAL company's form must not be opened (calls %d, queued %v)", f.form.calls, f.q.Kinds())
	}

	items := f.items(t)
	if len(items) != 1 || items[0].Reason != manualreasonenum.MANUAL_COMPANY || items[0].Status != manualstatusenum.PENDING {
		t.Fatalf("items = %+v", items)
	}
	if it := items[0]; it.JdSnapshot != "Go" || it.MatchScore == nil || *it.MatchScore != 80 || it.Tier != 1 || it.JobPostedAt == nil {
		t.Errorf("snapshot = jd %q score %v tier %d posted %v", it.JdSnapshot, it.MatchScore, it.Tier, it.JobPostedAt)
	}
	if f.matchStatus(t) != matchstatusenum.BLOCKED {
		t.Errorf("match = %s, want BLOCKED", f.matchStatus(t))
	}

	// the user's own AUTO wins over the company's MANUAL
	_, other := f.otherMatch(t, 1, 70)
	_, err := f.repo.UserCompanyPrefRepository.Save(ctx, entity.UserCompanyPref{
		UserId: f.user.ID, CompanyId: f.company.ID, ApplyMode: companyapplymodeenum.AUTO,
	}, nil)
	must(t, err)

	must(t, f.svc.ScheduleNext(ctx, f.user.ID))
	if !slices.Contains(f.q.Kinds(), queue.KindApplyJob) {
		t.Errorf("with the user's AUTO override the match should be scheduled (queued %v)", f.q.Kinds())
	}
	if m, _ := f.repo.UserJobMatchRepository.GetById(ctx, f.user.ID, other.ID, nil); m.Status != matchstatusenum.QUEUED {
		t.Errorf("overridden match = %s", m.Status)
	}
}

func TestByHandJobsAreListedWhileTheSwitchIsOff(t *testing.T) {
	f := setup(t)
	ctx := context.Background()

	controls, err := f.controls.GetOrCreate(ctx, f.user.ID)
	must(t, err)
	controls.State = controlstateenum.STOPPED
	_, err = f.repo.UserControlsRepository.Save(ctx, controls, nil)
	must(t, err)

	_, kekaMatch := f.companyMatch(t, atsenum.KEKA) // no form handler
	manualCo, manualMatch := f.companyMatch(t, atsenum.GREENHOUSE)
	reason := applymodereasonenum.SET_BY_ADMIN
	must(t, f.repo.CompanyRepository.SetApplyMode(ctx, manualCo.ID, companyapplymodeenum.MANUAL, &reason, nil))

	must(t, f.svc.Tick(ctx))

	byMatch := map[string]entity.ManualApplyItem{}
	for _, it := range f.items(t) {
		byMatch[it.MatchId] = it
	}
	if it := byMatch[kekaMatch.ID]; it.Reason != manualreasonenum.NO_HANDLER || it.Status != manualstatusenum.PENDING {
		t.Errorf("Keka job item = %+v", it)
	}
	if it := byMatch[manualMatch.ID]; it.Reason != manualreasonenum.MANUAL_COMPANY || it.Status != manualstatusenum.PENDING {
		t.Errorf("MANUAL company item = %+v", it)
	}

	// a job the bot can fill waits for the switch: not listed, not scheduled
	if _, listed := byMatch[f.match.ID]; listed || f.matchStatus(t) != matchstatusenum.QUEUED || len(f.q.Kinds()) != 0 {
		t.Errorf("bot-applied match: listed %t, status %s, queued %v", listed, f.matchStatus(t), f.q.Kinds())
	}
}

func TestBlocksInARowSwitchTheCompanyToManual(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	notifier := &fakeNotifier{}
	f.svc.notifier, f.svc.settings.BlocksBeforeManual = notifier, 3

	// a real attempt that hits a CAPTCHA: parked with its reason, counted once
	f.form.result = applier.ApplyResult{Outcome: applier.OutcomeCaptcha, Screenshot: []byte("jpeg")}
	must(t, f.run(t, false))
	if items := f.items(t); len(items) != 1 || items[0].Reason != manualreasonenum.CAPTCHA || items[0].ScreenshotKey == nil {
		t.Fatalf("items = %+v", items)
	}

	company := func() entity.Company {
		c, err := f.repo.CompanyRepository.GetById(ctx, f.company.ID, nil)
		must(t, err)
		return *c
	}
	if c := company(); c.ConsecutiveBlocks != 1 || c.ApplyMode == companyapplymodeenum.MANUAL {
		t.Fatalf("after one block: %d %s", c.ConsecutiveBlocks, c.ApplyMode)
	}

	// a form that went through starts the count again
	f.svc.trackBlocks(ctx, company(), applier.OutcomeFilled, f.user.ID)
	if c := company(); c.ConsecutiveBlocks != 0 {
		t.Fatalf("after a success the count is %d", c.ConsecutiveBlocks)
	}

	for range 3 {
		f.svc.trackBlocks(ctx, company(), applier.OutcomeLogin, f.user.ID)
	}

	c := company()
	if c.ApplyMode != companyapplymodeenum.MANUAL || c.ApplyModeReason == nil || *c.ApplyModeReason != applymodereasonenum.BLOCKED_REPEATEDLY {
		t.Fatalf("after 3 blocks: %s %v", c.ApplyMode, c.ApplyModeReason)
	}
	if len(notifier.switched) != 1 || !slices.Contains(notifier.told[0], f.user.ID) {
		t.Errorf("users told = %v", notifier.told)
	}

	// already MANUAL: no second alert
	f.svc.trackBlocks(ctx, c, applier.OutcomeLogin, f.user.ID)
	if len(notifier.switched) != 1 {
		t.Errorf("alerted %d times", len(notifier.switched))
	}
}

func TestOneItemPerJobInPriorityOrder(t *testing.T) {
	f := setup(t)
	ctx := context.Background()

	park := func(m entity.UserJobMatch, job entity.Job, reason manualreasonenum.ManualReason) {
		t.Helper()
		_, err := f.svc.park(ctx, f.tx, parkInput{match: m, job: job, reason: reason, detail: string(reason)})
		must(t, err)
	}

	park(f.match, f.job, manualreasonenum.CAPTCHA)
	park(f.match, f.job, manualreasonenum.LOGIN_REQUIRED) // the same job again: reopens its item
	if items := f.items(t); len(items) != 1 || items[0].Reason != manualreasonenum.LOGIN_REQUIRED {
		t.Fatalf("one item per job, got %+v", items)
	}

	tier2Job, tier2 := f.otherMatch(t, 2, 95)
	tier1Job, tier1 := f.otherMatch(t, 1, 60)
	park(tier2, tier2Job, manualreasonenum.NO_HANDLER)
	park(tier1, tier1Job, manualreasonenum.NO_HANDLER)

	list, err := f.svc.ListManual(ctx, f.user.ID, ListManualRequest{})
	must(t, err)
	got := make([]string, 0, len(list.Items))
	for _, it := range list.Items {
		got = append(got, it.MatchId)
	}
	// tier first, then score
	want := []string{f.match.ID, tier1.ID, tier2.ID}
	if !slices.Equal(got, want) || list.PendingCount != 3 {
		t.Errorf("order = %v, want %v (pending %d)", got, want, list.PendingCount)
	}
}

func TestSnoozeSkipAndArchive(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	f.svc.settings.ManualSnoozeDays, f.svc.settings.ManualArchiveAfter = 1, 14*24*time.Hour

	item, err := f.svc.park(ctx, f.tx, parkInput{match: f.match, job: f.job, reason: manualreasonenum.NO_HANDLER})
	must(t, err)

	// snoozed until tomorrow at the start of the active hours (00:00 in the fixture), Asia/Kolkata
	snoozed, err := f.svc.SnoozeManualItem(ctx, f.user.ID, item.ID)
	must(t, err)
	ist, _ := time.LoadLocation("Asia/Kolkata")
	today := time.Now().In(ist)
	tomorrow := time.Date(today.Year(), today.Month(), today.Day()+1, 0, 0, 0, 0, ist)
	if snoozed.Status != manualstatusenum.SNOOZED || snoozed.SnoozeUntil == nil || !snoozed.SnoozeUntil.Equal(tomorrow) {
		t.Fatalf("snoozed = %s until %v, want %v", snoozed.Status, snoozed.SnoozeUntil, tomorrow)
	}
	if list, _ := f.svc.ListManual(ctx, f.user.ID, ListManualRequest{}); list.Total != 0 {
		t.Error("a snoozed item is hidden from the pending list")
	}

	// the snooze ends
	f.svc.now = func() time.Time { return tomorrow.Add(time.Minute) }
	must(t, f.svc.TidyManualList(ctx))
	if back, _ := f.svc.GetManualItem(ctx, f.user.ID, item.ID); back.Status != manualstatusenum.PENDING {
		t.Fatalf("after the snooze = %s", back.Status)
	}

	// still pending two weeks on: archived
	f.svc.now = func() time.Time { return time.Now().Add(15 * 24 * time.Hour) }
	must(t, f.svc.TidyManualList(ctx))
	if old, _ := f.svc.GetManualItem(ctx, f.user.ID, item.ID); old.Status != manualstatusenum.ARCHIVED {
		t.Fatalf("after 15 days = %s", old.Status)
	}
	if _, err := f.svc.SkipManualItem(ctx, f.user.ID, item.ID); err == nil || err.Code != 409 {
		t.Errorf("an archived item can't be skipped: %+v", err)
	}

	// skip: hidden for good, the match rejected
	f.svc.now = time.Now
	job, m := f.otherMatch(t, 1, 70)
	other, err := f.svc.park(ctx, f.tx, parkInput{match: m, job: job, reason: manualreasonenum.NO_HANDLER})
	must(t, err)
	skipped, err := f.svc.SkipManualItem(ctx, f.user.ID, other.ID)
	must(t, err)
	if got, _ := f.repo.UserJobMatchRepository.GetById(ctx, f.user.ID, m.ID, nil); skipped.Status != manualstatusenum.SKIPPED ||
		got.Status != matchstatusenum.REJECTED {
		t.Errorf("skip: item %s, match %s", skipped.Status, got.Status)
	}
}

func TestAppliedByHandGoesToHistory(t *testing.T) {
	f := setup(t)
	ctx := context.Background()

	item, err := f.svc.park(ctx, f.tx, parkInput{match: f.match, job: f.job, reason: manualreasonenum.MANUAL_COMPANY})
	must(t, err)

	done, err := f.svc.MarkManualApplied(ctx, f.user.ID, item.ID)
	must(t, err)
	if done.Status != manualstatusenum.APPLIED || f.matchStatus(t) != matchstatusenum.APPLIED {
		t.Fatalf("applied: item %s, match %s", done.Status, f.matchStatus(t))
	}

	var apps []entity.Application
	must(t, f.tx.Where("user_id = ?", f.user.ID).Find(&apps).Error)
	if len(apps) != 1 || apps[0].Origin != applicationoriginenum.MANUAL || apps[0].IsDryRun || apps[0].ResumeVersionId != f.match.ResumeVersionId {
		t.Errorf("history = %+v", apps)
	}
}

func TestManualDetailsCopyPanel(t *testing.T) {
	f := setup(t)
	ctx := context.Background()

	phone, code, linkedin, notice := "9876543210", "+91", "https://linkedin.com/in/asha", 30
	must(t, f.tx.Model(&entity.Profile{}).Where("user_id = ?", f.user.ID).Updates(map[string]interface{}{
		"phone_number": phone, "phone_country_code": code, "linkedin_url": linkedin, "notice_period_days": notice,
	}).Error)
	must(t, f.tx.Create(&entity.Answer{UserId: f.user.ID, Key: "why_us", Question: "Why do you want to join?", Type: "TEXT", Value: "The team."}).Error)

	item, err := f.svc.park(ctx, f.tx, parkInput{
		match: f.match, job: f.job, reason: manualreasonenum.NEEDS_INPUT,
		answers: entity.FilledAnswers{{Label: "First Name", Value: "Asha", Source: SourceProfile}, {Label: "Resume", Value: "cv.pdf", Source: sourceResume}},
	})
	must(t, err)

	d, err := f.svc.GetManualDetails(ctx, f.user.ID, item.ID)
	must(t, err)

	p := d.CopyPanel
	if p.FullName == nil || *p.FullName != "Asha Rao" || p.Phone == nil || *p.Phone != "+91 9876543210" ||
		p.LinkedIn == nil || *p.LinkedIn != linkedin || p.NoticePeriodDays == nil || *p.NoticePeriodDays != 30 {
		t.Errorf("copy panel = %+v", p)
	}

	labels := make([]string, 0, len(p.Answers))
	for _, a := range p.Answers {
		labels = append(labels, a.Label)
	}
	if !slices.Equal(labels, []string{"First Name", "Why do you want to join?"}) {
		t.Errorf("prepared answers = %v (the resume upload has nothing to copy)", labels)
	}

	if d.ApplyURL != f.job.ApplyURL || d.JdSnapshot != "Go" || d.ResumeFileName != "Asha Rao.pdf" ||
		d.ResumeDownloadURL != "/api/v1/manual-apply/"+item.ID+"/resume" {
		t.Errorf("details = url %q jd %q file %q download %q", d.ApplyURL, d.JdSnapshot, d.ResumeFileName, d.ResumeDownloadURL)
	}
}
