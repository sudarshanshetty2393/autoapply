package discover

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/featureenum"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/plan/plantest"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/planenum"

	"github.com/lib/pq"
	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/company"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/crawlstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/extractionstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/jobstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/matchstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/resumestateenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/versionstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/llm"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/storage/storagetest"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/testutil"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/resumedoc"
)

type fakeAI struct {
	mu        sync.Mutex // the two texts are written at once
	err       error
	people    []llm.Person
	searchErr error
	searches  int
	drafts    int
}

func (f *fakeAI) CanFindPeople() bool { return true }
func (f *fakeAI) FindPeople(context.Context, llm.PeopleRequest) ([]llm.Person, error) {
	f.searches++
	return f.people, f.searchErr
}

func (f *fakeAI) HasLLM() bool { return true }
func (f *fakeAI) WriteDraft(context.Context, llm.DraftRequest) (llm.Draft, string, error) {
	f.mu.Lock()
	f.drafts++
	f.mu.Unlock()
	return llm.Draft{Body: "I build Kafka consumers in Java. I led 40 engineers on Kubernetes."}, "fake", f.err
}

type fakeReviewer struct{}

func (fakeReviewer) ReviewFit(context.Context, queue.FitReviewArgs) error { return nil }

type fakeHandlers struct{}

func (fakeHandlers) HasHandler(a atsenum.ATS) bool { return a == atsenum.GREENHOUSE }

type fakeResumes struct{}

func (fakeResumes) Contact(context.Context, string) resumedoc.Contact {
	return resumedoc.Contact{Name: "Arjun Mehta", Email: "arjun@example.test"}
}

type env struct {
	tx          *gorm.DB
	svc         *discoverService
	ai          *fakeAI
	repo        repository.Repository
	user, other entity.User
	company     entity.Company
	jobs        map[string]entity.Job
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func ok(t *testing.T, err httperror.AppError) {
	t.Helper()
	if err != nil {
		t.Fatal(err.Message)
	}
}

func newEnv(t *testing.T) *env {
	t.Helper()
	tx := testutil.TxDB(t)
	repo := repository.NewRepository(tx)
	e := &env{
		tx: tx, repo: repo, ai: &fakeAI{}, jobs: map[string]entity.Job{},
		user: testutil.CreateUser(t, tx, "find@example.test"), other: testutil.CreateUser(t, tx, "find-other@example.test"),
	}
	e.svc = NewDiscoverService(repo, &queue.RecordingQueue{}, e.ai, fakeReviewer{}, fakeHandlers{}, fakeResumes{}, storagetest.NewMemoryStorage(),
		plantest.New(tx), Settings{
			DefaultDays: 30, SeenDays: 14, PageSize: 20, FitWeight: 0.5, AlertMinFit: 45, AlertJobs: 5, MaxTextChars: 5000,
			Referral: ReferralSettings{
				ShowPeople: 4, MinPeople: 2, Keep: 14 * 24 * time.Hour, Retry: 24 * time.Hour, SearchesPerAsk: 2, MaxSearchesPerDay: 200, Rewrites: 3,
			},
		}).(*discoverService)
	plantest.Give(t, tx, e.user.ID, planenum.PRO)
	plantest.Give(t, tx, e.other.ID, planenum.PRO)

	now := time.Now()
	years := 1.5
	text := "Backend Developer Acme Built Kafka consumers in Java. Java Kafka PostgreSQL"
	resume := entity.Resume{
		UserId: e.user.ID, Name: "Backend", State: resumestateenum.CONFIRMED, IsActive: true, IsDefault: true,
		RoleTags: pq.StringArray{"Backend"}, Skills: pq.StringArray{"Java", "Kafka", "PostgreSQL"}, SkillsConfirmedAt: &now,
	}
	must(t, tx.Create(&resume).Error)
	version := entity.ResumeVersion{
		ResumeId: resume.ID, UserId: e.user.ID, VersionNo: 1, StorageKey: "k", FileName: "cv.pdf", ContentType: "application/pdf",
		Sha256: strings.Repeat("a", 64), Status: versionstatusenum.CONFIRMED, ExtractionStatus: extractionstatusenum.DONE,
		ExtractedText: &text, FocusExperienceYears: &years,
		Structured: entity.JSON[entity.ResumeStructured]{Val: &entity.ResumeStructured{Doc: resumedoc.Doc{
			Skills: []string{"Java", "Kafka", "PostgreSQL"},
			Experience: []resumedoc.Role{{
				Title: "Backend Developer", Company: "Acme", Bullets: []string{"Built Kafka consumers in Java"},
			}},
		}}},
	}
	must(t, tx.Create(&version).Error)
	must(t, tx.Model(&resume).Update("current_version_id", version.ID).Error)

	e.company = entity.Company{
		Name: "Zephyrtest", Slug: "zephyrtest", CareersURL: "https://example.test/z", ATS: atsenum.GREENHOUSE, IsActive: true,
		CrawlStatus: crawlstatusenum.OK,
	}
	must(t, tx.Create(&e.company).Error)
	e.addJob(t, "good", "Backend Engineer", "Bengaluru, India", "Java, Kafka and PostgreSQL. 1-3 years of experience.", now)
	e.addJob(t, "senior", "Senior Backend Engineer", "Bengaluru, India", "Java and Kafka. 8+ years of experience.", now)
	e.addJob(t, "sales", "Account Executive", "Mumbai, India", "Cold calling and Salesforce.", now)
	e.addJob(t, "abroad", "Backend Engineer", "Berlin, Germany", "Java and Kafka.", now)
	e.addJob(t, "old", "Backend Engineer II", "Pune, India", "Java and Kafka.", now.AddDate(0, 0, -50))

	return e
}

func (e *env) addJob(t *testing.T, key, title, location, jd string, posted time.Time) {
	t.Helper()
	j := entity.Job{
		CompanyId: e.company.ID, Source: atsenum.GREENHOUSE, ATS: atsenum.GREENHOUSE, ExternalId: "ztest-900" + key, Title: title,
		Locations: pq.StringArray{location}, JdText: jd, JdHash: "z-" + key, DedupHash: "z-" + key, Status: jobstatusenum.OPEN,
		ApplyURL: "https://example.test/z/jobs/900" + key, PostedAt: &posted, FirstSeenAt: posted, LastSeenAt: time.Now(),
		ExperienceText: company.ExperienceIn(jd),
	}
	j.JobFacts = company.ReadFacts(j)
	must(t, e.tx.Create(&j).Error)
	e.jobs[key] = j
}

func (e *env) list(t *testing.T, req ListRequest) string {
	t.Helper()
	req.CompanyId = e.company.ID
	resp, err := e.svc.List(context.Background(), e.user.ID, req)
	ok(t, err)
	keys := []string{}
	for _, c := range resp.Jobs {
		for k, j := range e.jobs {
			if j.ID == c.Id {
				keys = append(keys, k)
			}
		}
	}
	if resp.Total != len(resp.Jobs) {
		t.Errorf("total %d for %d jobs", resp.Total, len(resp.Jobs))
	}

	return strings.Join(keys, " ")
}

func TestListFiltersAndRanks(t *testing.T) {
	e := newEnv(t)
	for _, c := range []struct {
		name string
		req  ListRequest
		want string
	}{
		{"best first, India, recent", ListRequest{}, "good senior sales"},
		{"text matches the company too", ListRequest{Text: "zephyr backend"}, "good senior"},
		{"wildcards are plain text", ListRequest{Text: "%"}, ""},
		{"city", ListRequest{Cities: "mumbai"}, "sales"},
		{"band", ListRequest{Band: "JUNIOR", Kinds: "BACKEND"}, "good"},
		{"skill", ListRequest{Skill: "postgres"}, "good"},
		{"lowest fit", ListRequest{MinFit: 60}, "good"},
	} {
		if got := e.list(t, c.req); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	if got := e.list(t, ListRequest{Abroad: true, Days: 90}); len(strings.Fields(got)) != 5 {
		t.Errorf("abroad and old: %q", got)
	}
}

func TestSavedJobsAreTheUsersOwn(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	ok(t, e.svc.Save(ctx, e.user.ID, e.jobs["old"].ID, true))
	ok(t, e.svc.Save(ctx, e.user.ID, e.jobs["old"].ID, true)) // twice is fine
	ok(t, e.svc.Save(ctx, e.other.ID, e.jobs["sales"].ID, true))
	if got := e.list(t, ListRequest{Saved: true}); got != "old" {
		t.Errorf("saved: %q", got)
	}
	ok(t, e.svc.Save(ctx, e.user.ID, e.jobs["old"].ID, false))
	if got := e.list(t, ListRequest{Saved: true}); got != "" {
		t.Errorf("after removing: %q", got)
	}
}

func TestPickMakesOneMatchToReview(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	id := e.jobs["senior"].ID
	first, err := e.svc.Pick(ctx, e.user.ID, id)
	ok(t, err)
	again, err := e.svc.Pick(ctx, e.user.ID, id)
	ok(t, err)
	if first.MatchId == "" || first != again {
		t.Fatalf("picked %v then %v", first, again)
	}
	m, err := e.repo.UserJobMatchRepository.GetById(ctx, e.user.ID, first.MatchId, nil)
	ok(t, err)
	if m == nil || m.Status != matchstatusenum.REVIEW || !m.Picked {
		t.Fatalf("match %+v", m)
	}

	must(t, e.tx.Model(m).Update("status", matchstatusenum.REJECTED).Error)
	back, err := e.svc.Pick(ctx, e.user.ID, id)
	ok(t, err)
	m, _ = e.repo.UserJobMatchRepository.GetById(ctx, e.user.ID, back.MatchId, nil)
	if back != first || m.Status != matchstatusenum.REVIEW {
		t.Errorf("a rejected job didn't come back to review: %+v", m)
	}

	must(t, e.tx.Model(m).Update("status", matchstatusenum.APPLIED).Error)
	_, err = e.svc.Pick(ctx, e.user.ID, id)
	ok(t, err)
	if m, _ = e.repo.UserJobMatchRepository.GetById(ctx, e.user.ID, back.MatchId, nil); m.Status != matchstatusenum.APPLIED {
		t.Errorf("picking an applied job changed it to %s", m.Status)
	}
	if _, err := e.svc.Pick(ctx, e.other.ID, id); err == nil || err.Message != MsgNeedResume {
		t.Errorf("no resume: %v", err)
	}
}

func TestDraftDropsWhatTheResumeDoesNotSay(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	id := e.jobs["good"].ID
	e.svc.plans = plantest.With(e.tx, plantest.Only(featureenum.MESSAGES, 1))
	d, err := e.svc.Draft(ctx, e.user.ID, id, DraftRequest{Kind: llm.DraftCoverLetter})
	ok(t, err)
	if !strings.HasPrefix(d.Body, "Dear Zephyrtest hiring team,") || !strings.Contains(d.Body, "Kafka consumers in Java") ||
		strings.Contains(d.Body, "Kubernetes") || len(d.Removed) != 1 || d.DraftsLeft != 0 || d.DraftTries != 2 {
		t.Errorf("draft %+v", d)
	}

	e.ai.err = context.DeadlineExceeded // a failed draft isn't counted
	if _, err := e.svc.Draft(ctx, e.user.ID, id, DraftRequest{Kind: llm.DraftWhyRole}); err == nil {
		t.Error("a failed draft succeeded")
	}
	e.ai.err = nil
	for want := 1; want >= 0; want-- { // one credit covers three drafts for the same job
		d, err = e.svc.Draft(ctx, e.user.ID, id, DraftRequest{Kind: llm.DraftWhyRole})
		ok(t, err)
		if d.DraftTries != want {
			t.Errorf("%d tries left, want %d", d.DraftTries, want)
		}
	}
	if _, err := e.svc.Draft(ctx, e.user.ID, id, DraftRequest{Kind: llm.DraftWhyRole}); err == nil ||
		err.Code != httperror.PAYMENT_REQUIRED {
		t.Errorf("over the limit: %v", err)
	}
}

func TestCheckAJobFromElsewhere(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	r, err := e.svc.Check(ctx, e.user.ID, CheckRequest{URL: e.jobs["good"].ApplyURL + "/apply?utm_source=x"})
	ok(t, err)
	if r.JobId != e.jobs["good"].ID {
		t.Errorf("link found %q", r.JobId)
	}
	if _, err := e.svc.Check(ctx, e.user.ID, CheckRequest{URL: "https://example.test/other/12"}); err == nil || err.Message != MsgPasteText {
		t.Errorf("unknown link: %v", err)
	}
	r, err = e.svc.Check(ctx, e.user.ID, CheckRequest{Text: "Backend Engineer\n" + strings.Repeat("You will build services in Java with Kafka. ", 8)})
	ok(t, err)
	if r.Fit < goodFrom || len(r.Checks) != 3 {
		t.Errorf("pasted: %+v", r)
	}
}

func TestGetExplainsTheScore(t *testing.T) {
	e := newEnv(t)
	d, err := e.svc.Get(context.Background(), e.user.ID, e.jobs["senior"].ID)
	ok(t, err)
	if d.Fit > farCap || len(d.Checks) != 3 || !d.BotCanFill || !d.Open || d.JdText == "" || len(d.People) == 0 {
		t.Errorf("detail %+v", d)
	}
}

func TestALeadershipTitleIsNotAFitForAJunior(t *testing.T) {
	two, years := 2, 1.5
	p := newPerson([]string{"Backend"}, "", []string{"Java"}, &years)
	b := repository.JobBrief{Kinds: pq.StringArray{"BACKEND"}, Skills: pq.StringArray{"Java"}, ExpMin: &two}
	for level, most := range map[string]int{"MANAGER": farCap, "STAFF": farCap, "SENIOR": 90, "MID": 100} {
		b.Level = level
		if got := p.score(b).total; got > most {
			t.Errorf("%s scores %d, at most %d", level, got, most)
		}
	}
}

func TestAReviewCountsInTheScoreEverywhere(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	id := e.jobs["good"].ID
	before, err := e.svc.Get(ctx, e.user.ID, id)
	ok(t, err)
	p, _, _, err := e.svc.person(ctx, e.user.ID)
	ok(t, err)
	ok(t, e.repo.FitReviewRepository.Save(ctx, entity.FitReview{
		UserId: e.user.ID, JobId: id, ResumeVersionId: p.versionId, Score: 20, Verdict: "WEAK", Provider: "fake",
		Reasons: pq.StringArray{}, Gaps: pq.StringArray{},
	}, nil))
	after, err := e.svc.Get(ctx, e.user.ID, id)
	ok(t, err)
	list, err := e.svc.List(ctx, e.user.ID, ListRequest{CompanyId: e.company.ID, Text: "Backend", Band: "JUNIOR"})
	ok(t, err)
	if want := (before.Fit + 20 + 1) / 2; after.Fit != want || len(list.Jobs) != 1 || list.Jobs[0].Fit != want {
		t.Errorf("fit %d then %d (list %v), want %d", before.Fit, after.Fit, list.Jobs, want)
	}
}

func TestPickingACopyOfAnAppliedJobIsTheSameApplication(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	first, err := e.svc.Pick(ctx, e.user.ID, e.jobs["good"].ID)
	ok(t, err)
	must(t, e.tx.Model(&entity.UserJobMatch{}).Where("id = ?", first.MatchId).Update("status", matchstatusenum.APPLIED).Error)
	must(t, e.tx.Model(&entity.Job{}).Where("id = ?", e.jobs["abroad"].ID).Update("dedup_hash", e.jobs["good"].DedupHash).Error)
	second, err := e.svc.Pick(ctx, e.user.ID, e.jobs["abroad"].ID)
	ok(t, err)
	if second != first {
		t.Errorf("a copy of an applied job made another match: %v, %v", first, second)
	}
}

func TestALinkOnlyNamesAJobOnItsOwnSite(t *testing.T) {
	e := newEnv(t)
	id := e.jobs["good"].ExternalId
	for link, want := range map[string]string{
		"https://other.test/jobs/" + id:                 "",
		"https://careers.zephyr.test/open?gh_jid=" + id: e.jobs["good"].ID,
		e.jobs["good"].ApplyURL + "?utm=x":              e.jobs["good"].ID,
	} {
		got, err := e.repo.JobRepository.FindOpenByURL(context.Background(), link, nil)
		ok(t, err)
		if got != want {
			t.Errorf("%s: job %q, want %q", link, got, want)
		}
	}
}

type fakeAlerts struct{ sent []string }

func (f *fakeAlerts) FollowedJobs(_ context.Context, _ string, text string, _ *gorm.DB) httperror.AppError {
	f.sent = append(f.sent, text)
	return nil
}

func TestFollowedCompaniesAlertOnceAboutNewFittingJobs(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	chat := int64(987654321)
	must(t, e.tx.Create(&entity.NotificationSettings{UserId: e.user.ID, TelegramChatId: &chat, OnFollowed: true}).Error)
	ok(t, e.svc.Follow(ctx, e.user.ID, e.company.ID, true))
	ok(t, e.svc.Follow(ctx, e.user.ID, e.company.ID, true))
	ids, err := e.svc.Followed(ctx, e.user.ID)
	ok(t, err)
	if len(ids.CompanyIds) != 1 || ids.CompanyIds[0] != e.company.ID {
		t.Fatalf("followed %v", ids)
	}
	if others, _ := e.svc.Followed(ctx, e.other.ID); len(others.CompanyIds) != 0 {
		t.Errorf("another user follows %v", others)
	}

	alerts := &fakeAlerts{}
	mine := func() int { // other users of a shared database may be alerted too
		n := 0
		for _, m := range alerts.sent {
			if strings.Contains(m, "Zephyrtest") {
				n++
			}
		}
		return n
	}
	at := func(d time.Duration) { e.svc.now = func() time.Time { return time.Now().Add(d) } }
	at(10 * time.Minute)
	ok(t, e.svc.SendFollowAlerts(ctx, alerts))
	if mine() != 0 {
		t.Errorf("jobs from before following were sent: %v", alerts.sent)
	}

	came := time.Now().Add(time.Hour)
	e.addJob(t, "fresh", "Java Backend Engineer", "Pune, India", "Java, Kafka and PostgreSQL. 1-2 years of experience.", came)
	e.addJob(t, "misfit", "Regional Sales Manager", "Pune, India", "Cold calling. 9+ years of experience.", came)
	for _, d := range []time.Duration{61 * time.Minute, 2 * time.Hour, 3 * time.Hour} { // too fresh, sent, already sent
		at(d)
		ok(t, e.svc.SendFollowAlerts(ctx, alerts))
	}
	all := strings.Join(alerts.sent, "")
	if mine() != 1 || !strings.Contains(all, "Java Backend Engineer") || strings.Contains(all, "Sales") {
		t.Errorf("alerts %v", alerts.sent)
	}
	e.svc.now = time.Now
	if got := e.list(t, ListRequest{Followed: true, Band: "JUNIOR"}); !strings.Contains(got, "fresh") {
		t.Errorf("following lists %q", got)
	}
}
