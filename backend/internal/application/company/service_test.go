package company

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/planenum"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/plan/plantest"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/applymodereasonenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/companyapplymodeenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/crawlstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/detectstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/jobstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/source"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/testutil"
)

// fakeSource serves whatever records the test sets.
type fakeSource struct {
	records []source.JobRecord
	err     error
}

func (f *fakeSource) ATS() atsenum.ATS               { return atsenum.GREENHOUSE }
func (f *fakeSource) Detect(u string) (string, bool) { return source.NewGreenhouse(nil).Detect(u) }
func (f *fakeSource) FetchJobs(context.Context, entity.Company) ([]source.JobRecord, error) {
	return f.records, f.err
}

// incremental is the Workday-like board of the current test's env.
var incremental *fakeIncremental

// fakeIncremental is a Workday-like board: it says which jobs it was told are already stored.
type fakeIncremental struct {
	records []source.JobRecord
	known   map[string]bool
}

func (f *fakeIncremental) ATS() atsenum.ATS             { return atsenum.WORKDAY }
func (f *fakeIncremental) Detect(string) (string, bool) { return "", false }
func (f *fakeIncremental) FetchJobs(context.Context, entity.Company) ([]source.JobRecord, error) {
	return f.records, nil
}

func (f *fakeIncremental) FetchJobsKnowing(_ context.Context, _ entity.Company, known map[string]bool) ([]source.JobRecord, error) {
	f.known = known
	return f.records, nil
}

// fakeHandlers says which job boards have a form handler.
type fakeHandlers map[atsenum.ATS]bool

func (f fakeHandlers) HasHandler(ats atsenum.ATS) bool { return f[ats] }

type recordingListener struct{ ids, closed []string }

func (r *recordingListener) JobsChanged(_ context.Context, ids []string, _ *gorm.DB) httperror.AppError {
	r.ids = append(r.ids, ids...)
	return nil
}

func (r *recordingListener) JobsClosed(_ context.Context, ids []string, _ *gorm.DB) httperror.AppError {
	r.closed = append(r.closed, ids...)
	return nil
}

func record(id string, title string, jd string) source.JobRecord {
	posted := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	return source.JobRecord{ExternalId: id, Title: title, Locations: []string{"Bengaluru"}, JdText: jd, ApplyURL: "https://x/" + id, PostedAt: &posted}
}

func newEnv(t *testing.T) (*companyService, *fakeSource, *recordingListener, *queue.RecordingQueue, repository.Repository, *gorm.DB) {
	t.Helper()

	tx := testutil.TxDB(t)
	repo := repository.NewRepository(tx)
	src := &fakeSource{}
	listener := &recordingListener{}
	q := &queue.RecordingQueue{}
	incremental = &fakeIncremental{}

	fetcher := source.NewFetcher(source.FetcherConfig{
		UserAgent: "test", Timeout: 5 * time.Second, HostRatePerSecond: 100, HostBurst: 10, MaxBodyBytes: 1 << 20,
	})
	svc := NewCompanyService(repo.CompanyRepository, repo.UserCompanyPrefRepository, repo.JobRepository, repo.Transactor, q,
		source.NewRegistryWith(fetcher, src, source.NewLever(fetcher), incremental), fakeHandlers{atsenum.GREENHOUSE: true}, listener, plantest.New(tx),
		Settings{Interval: 6 * time.Hour, MaxJobsPerCompany: 1000, MaxAttempts: 3, DueBatchSize: 100, DetectTimeout: 5 * time.Second}).(*companyService)

	return svc, src, listener, q, repo, tx
}

func TestCrawlSyncsJobs(t *testing.T) {
	svc, src, listener, _, repo, _ := newEnv(t)
	ctx := context.Background()

	created, err := svc.SeedCompany(ctx, "Acme Test Co", "https://boards.greenhouse.io/acmetestco", atsenum.GREENHOUSE, "acmetestco", "STARTUP")
	if err != nil || !created {
		t.Fatalf("seed = %v %+v", created, err)
	}
	again, _ := svc.SeedCompany(ctx, "Acme Test Co", "https://boards.greenhouse.io/acmetestco", atsenum.GREENHOUSE, "AcmeTestCo", "")
	if again {
		t.Error("seeding the same board twice must be skipped")
	}

	company, _ := repo.CompanyRepository.GetByBoard(ctx, atsenum.GREENHOUSE, "acmetestco", nil)

	src.records = []source.JobRecord{record("1", "Backend Engineer", "Go and Kafka"), record("2", "Frontend Engineer", "React"), record("3", "Data Engineer", "Spark")}
	if err := svc.CrawlCompany(ctx, company.ID, false); err != nil {
		t.Fatal(err)
	}

	if len(listener.ids) != 3 {
		t.Errorf("first crawl should report 3 new jobs, got %d", len(listener.ids))
	}

	// second crawl: 1 unchanged, 2 changed JD, 3 gone, 4 new
	listener.ids = nil
	src.records = []source.JobRecord{record("1", "Backend Engineer", "Go and Kafka"), record("2", "Frontend Engineer", "React and TypeScript"), record("4", "SRE", "Kubernetes")}
	if err := svc.CrawlCompany(ctx, company.ID, false); err != nil {
		t.Fatal(err)
	}

	sort.Strings(listener.ids)
	if len(listener.ids) != 2 {
		t.Errorf("second crawl should report changed + new = 2, got %d", len(listener.ids))
	}

	jobs, _ := repo.JobRepository.GetAllByCompanyId(ctx, company.ID, nil)
	status := map[string]jobstatusenum.JobStatus{}
	for _, j := range jobs {
		status[j.ExternalId] = j.Status
	}

	want := map[string]jobstatusenum.JobStatus{"1": jobstatusenum.OPEN, "2": jobstatusenum.OPEN, "3": jobstatusenum.CLOSED, "4": jobstatusenum.OPEN}
	if fmt.Sprint(status) != fmt.Sprint(want) {
		t.Errorf("statuses = %v, want %v", status, want)
	}

	updated, _ := repo.CompanyRepository.GetById(ctx, company.ID, nil)
	if updated.CrawlStatus != crawlstatusenum.OK || updated.OpenJobs != 3 || updated.LastSuccessAt == nil {
		t.Errorf("company after crawl = %+v", updated)
	}

	// reappearing job is reopened and reported again
	listener.ids = nil
	src.records = append(src.records, record("3", "Data Engineer", "Spark"))
	_ = svc.CrawlCompany(ctx, company.ID, false)
	if len(listener.ids) != 1 {
		t.Errorf("reopened job should be reported, got %v", listener.ids)
	}
}

func TestCrawlFailures(t *testing.T) {
	svc, src, _, _, repo, _ := newEnv(t)
	ctx := context.Background()

	_, _ = svc.SeedCompany(ctx, "Broken Co", "https://boards.greenhouse.io/brokenco", atsenum.GREENHOUSE, "brokenco", "")
	company, _ := repo.CompanyRepository.GetByBoard(ctx, atsenum.GREENHOUSE, "brokenco", nil)

	src.err = fmt.Errorf("fetching: status 503")
	if err := svc.CrawlCompany(ctx, company.ID, false); err == nil {
		t.Error("temporary failure should ask for a retry")
	}

	if err := svc.CrawlCompany(ctx, company.ID, true); err != nil {
		t.Errorf("final attempt should not error: %+v", err)
	}

	src.err = fmt.Errorf("wrapped: %w", source.ErrNotFound)
	if err := svc.CrawlCompany(ctx, company.ID, false); err != nil {
		t.Errorf("missing board is permanent, no retry: %+v", err)
	}

	got, _ := repo.CompanyRepository.GetById(ctx, company.ID, nil)
	if got.CrawlStatus != crawlstatusenum.FAILED || got.ConsecutiveFailures != 2 || got.LastError == nil {
		t.Errorf("company = %+v", got)
	}
}

func TestABusySiteIsNotAskedAgainAtOnce(t *testing.T) {
	svc, src, _, _, repo, _ := newEnv(t)
	_, _ = svc.SeedCompany(context.Background(), "Slow Co", "https://boards.greenhouse.io/slowco", atsenum.GREENHOUSE, "slowco", "")
	company, _ := repo.CompanyRepository.GetByBoard(context.Background(), atsenum.GREENHOUSE, "slowco", nil)

	src.err = fmt.Errorf("list: %w", source.ErrNoTime)
	if err := svc.CrawlCompany(context.Background(), company.ID, false); err != nil {
		t.Errorf("a crawl out of time waits for the next check, got %+v", err)
	}
	if got, _ := repo.CompanyRepository.GetById(context.Background(), company.ID, nil); got.ConsecutiveFailures != 1 || got.LastCheckedAt == nil {
		t.Errorf("company = %+v, want one failure noted", got)
	}
}

func TestMarkCrawlWorksAfterTheCrawlsTimeIsUp(t *testing.T) {
	svc, _, _, _, repo, _ := newEnv(t)
	_, _ = svc.SeedCompany(context.Background(), "Late Co", "https://boards.greenhouse.io/lateco", atsenum.GREENHOUSE, "lateco", "")
	company, _ := repo.CompanyRepository.GetByBoard(context.Background(), atsenum.GREENHOUSE, "lateco", nil)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := svc.markCrawl(ctx, *company, crawlstatusenum.FAILED, "time is up"); err != nil {
		t.Fatalf("the failure must still be saved: %+v", err)
	}
	if got, _ := repo.CompanyRepository.GetById(context.Background(), company.ID, nil); got.CrawlStatus != crawlstatusenum.FAILED {
		t.Errorf("status = %v", got.CrawlStatus)
	}
}

func TestFailedChecksGetFurtherApart(t *testing.T) {
	svc := &companyService{settings: Settings{FailedMaxInterval: 72 * time.Hour}}
	for failures, want := range map[int]int{0: 12, 1: 12, 2: 24, 3: 48, 4: 72, 60: 72} {
		if got := svc.failedInterval(12*time.Hour, failures); got != time.Duration(want)*time.Hour {
			t.Errorf("%d failures: next check after %v, want %dh", failures, got, want)
		}
	}
	svc.settings.FailedMaxInterval = 0
	if got := svc.failedInterval(12*time.Hour, 5); got != 12*time.Hour {
		t.Errorf("no limit set: %v, want the normal interval", got)
	}
}

func TestAddCompanyAndDueCrawls(t *testing.T) {
	svc, _, _, q, _, tx := newEnv(t)
	ctx := context.Background()
	user := testutil.CreateUser(t, tx, "company-adder@example.test")
	if _, err := svc.AddCompany(ctx, user.ID, AddCompanyRequest{CareersURL: "https://boards.greenhouse.io/new-test-co"}); err == nil ||
		err.Code != httperror.PAYMENT_REQUIRED {
		t.Fatalf("adding a company on Free: %v", err)
	}
	plantest.Give(t, tx, user.ID, planenum.PRO)

	// saved at once; detection runs as a job
	resp, err := svc.AddCompany(ctx, user.ID, AddCompanyRequest{CareersURL: "https://boards.greenhouse.io/new-test-co"})
	if err != nil {
		t.Fatal(err)
	}
	if !resp.Created || resp.CrawlQueued || resp.Company.Name != "New Test Co" || resp.Company.DetectStatus != detectstatusenum.PENDING {
		t.Errorf("add = %+v", resp)
	}
	if kinds := q.Kinds(); len(kinds) != 1 || kinds[0] != queue.KindDetectCompany {
		t.Fatalf("queued = %v, want one detect job", kinds)
	}

	if err := svc.DetectCompany(ctx, resp.Company.Id, false); err != nil {
		t.Fatal(err)
	}
	got, _ := svc.GetCompany(ctx, user.ID, resp.Company.Id)
	if got.ATS != atsenum.GREENHOUSE || got.DetectStatus != detectstatusenum.DONE || got.ApplyMode != companyapplymodeenum.AUTO {
		t.Errorf("after detection = %+v", got.CompanyResponse)
	}

	dup, _ := svc.AddCompany(ctx, user.ID, AddCompanyRequest{CareersURL: "https://job-boards.greenhouse.io/NEW-TEST-CO"})
	if dup.Created || dup.Company.Id != resp.Company.Id {
		t.Errorf("same board should return the existing company: %+v", dup)
	}

	n, err := svc.QueueDueCrawls(ctx)
	if err != nil || n < 1 {
		t.Errorf("due crawls = %d %+v", n, err)
	}

	crawls := 0
	for _, k := range q.Kinds() {
		if k == queue.KindCrawlCompany {
			crawls++
		}
	}
	if crawls < 2 {
		t.Errorf("queued crawl jobs = %v", q.Kinds())
	}
}

func TestDetectSetsApplyMode(t *testing.T) {
	svc, _, _, q, repo, tx := newEnv(t)
	ctx := context.Background()
	user := testutil.CreateUser(t, tx, "company-detect@example.test")
	plantest.Give(t, tx, user.ID, planenum.PRO)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/careers": // a careers page that wants you signed in first
			http.Redirect(w, r, "/login?next=%2Fcareers", http.StatusFound)
		case "/jobs": // jobs on a board the bot has no form handler for
			_, _ = w.Write([]byte(`<html><a href="https://jobs.lever.co/leverco">Open roles</a></html>`))
		default:
			_, _ = w.Write([]byte(`<html><form><input name="password"></form></html>`))
		}
	}))
	defer srv.Close()

	add := func(path string) string {
		t.Helper()
		resp, err := svc.AddCompany(ctx, user.ID, AddCompanyRequest{CareersURL: srv.URL + path})
		if err != nil {
			t.Fatal(err)
		}
		if err := svc.DetectCompany(ctx, resp.Company.Id, false); err != nil {
			t.Fatal(err)
		}
		return resp.Company.Id
	}

	signIn, _ := repo.CompanyRepository.GetById(ctx, add("/careers"), nil)
	if signIn.ApplyMode != companyapplymodeenum.MANUAL || *signIn.ApplyModeReason != applymodereasonenum.LOGIN_REQUIRED {
		t.Errorf("sign-in wall: mode %s %v", signIn.ApplyMode, signIn.ApplyModeReason)
	}

	q.Jobs = nil
	lever, _ := repo.CompanyRepository.GetById(ctx, add("/jobs"), nil)
	if lever.ATS != atsenum.LEVER || lever.ApplyMode != companyapplymodeenum.MANUAL || *lever.ApplyModeReason != applymodereasonenum.NO_HANDLER {
		t.Errorf("no handler: %s %s %v", lever.ATS, lever.ApplyMode, lever.ApplyModeReason)
	}
	// a MANUAL company is still crawled and matched; only applying is by hand
	if kinds := q.Kinds(); len(kinds) != 2 || kinds[1] != queue.KindCrawlCompany {
		t.Errorf("after detection queued %v, want a crawl", kinds)
	}

	// unreachable page: retried, then marked failed
	dead, _ := svc.AddCompany(ctx, user.ID, AddCompanyRequest{CareersURL: "http://127.0.0.1:1/careers"})
	if err := svc.DetectCompany(ctx, dead.Company.Id, false); err == nil {
		t.Error("an unreachable page should ask for a retry")
	}
	_ = svc.DetectCompany(ctx, dead.Company.Id, true)
	failed, _ := repo.CompanyRepository.GetById(ctx, dead.Company.Id, nil)
	if failed.DetectStatus != detectstatusenum.FAILED || failed.LastError == nil {
		t.Errorf("after the last try = %s %v", failed.DetectStatus, failed.LastError)
	}
}

func TestRecheckApplyModes(t *testing.T) {
	svc, _, _, _, repo, _ := newEnv(t)
	ctx := context.Background()

	_, _ = svc.SeedCompany(ctx, "Ashby Co", "https://jobs.ashbyhq.com/ashbyco", atsenum.ASHBY, "ashbyco", "")
	_, _ = svc.SeedCompany(ctx, "Green Co", "https://boards.greenhouse.io/greenco", atsenum.GREENHOUSE, "greenco", "")
	ashby, _ := repo.CompanyRepository.GetByBoard(ctx, atsenum.ASHBY, "ashbyco", nil)
	green, _ := repo.CompanyRepository.GetByBoard(ctx, atsenum.GREENHOUSE, "greenco", nil)
	if ashby.ApplyMode != companyapplymodeenum.MANUAL || green.ApplyMode != companyapplymodeenum.AUTO {
		t.Fatalf("seeded modes: ashby %s, greenhouse %s", ashby.ApplyMode, green.ApplyMode)
	}

	// a company MANUAL for another reason stays MANUAL
	login := applymodereasonenum.LOGIN_REQUIRED
	_, _ = svc.SeedCompany(ctx, "Walled Co", "https://jobs.ashbyhq.com/walledco", atsenum.ASHBY, "walledco", "")
	walled, _ := repo.CompanyRepository.GetByBoard(ctx, atsenum.ASHBY, "walledco", nil)
	_ = repo.CompanyRepository.SetApplyMode(ctx, walled.ID, companyapplymodeenum.MANUAL, &login, nil)

	// an Ashby form handler ships; Greenhouse's goes away
	svc.handlers = fakeHandlers{atsenum.ASHBY: true}
	if _, err := svc.RecheckApplyModes(ctx); err != nil {
		t.Fatal(err)
	}

	for id, want := range map[string]companyapplymodeenum.CompanyApplyMode{
		ashby.ID: companyapplymodeenum.AUTO, green.ID: companyapplymodeenum.MANUAL, walled.ID: companyapplymodeenum.MANUAL,
	} {
		c, _ := repo.CompanyRepository.GetById(ctx, id, nil)
		if c.ApplyMode != want {
			t.Errorf("%s: mode %s, want %s", c.Name, c.ApplyMode, want)
		}
	}
	w, _ := repo.CompanyRepository.GetById(ctx, walled.ID, nil)
	if *w.ApplyModeReason != applymodereasonenum.LOGIN_REQUIRED {
		t.Errorf("walled reason = %v", *w.ApplyModeReason)
	}
}

func TestMyApplyModeIsPerUser(t *testing.T) {
	svc, _, _, _, repo, tx := newEnv(t)
	ctx := context.Background()
	me := testutil.CreateUser(t, tx, "mode-me@example.test")
	other := testutil.CreateUser(t, tx, "mode-other@example.test")

	_, _ = svc.SeedCompany(ctx, "Mode Co", "https://boards.greenhouse.io/modeco", atsenum.GREENHOUSE, "modeco", "")
	c, _ := repo.CompanyRepository.GetByBoard(ctx, atsenum.GREENHOUSE, "modeco", nil)

	set, err := svc.SetMyApplyMode(ctx, me.ID, c.ID, SetApplyModeRequest{ApplyMode: "MANUAL"})
	if err != nil || set.MyApplyMode == nil || *set.MyApplyMode != companyapplymodeenum.MANUAL || set.ApplyMode != companyapplymodeenum.AUTO {
		t.Fatalf("set = %+v %+v", set, err)
	}

	theirs, _ := svc.GetCompany(ctx, other.ID, c.ID)
	if theirs.MyApplyMode != nil {
		t.Errorf("another user sees an override: %v", *theirs.MyApplyMode)
	}

	cleared, _ := svc.SetMyApplyMode(ctx, me.ID, c.ID, SetApplyModeRequest{})
	if cleared.MyApplyMode != nil {
		t.Errorf("cleared = %v", *cleared.MyApplyMode)
	}
}

func TestCrawlKeepsStoredDetailsOfKnownJobs(t *testing.T) {
	svc, _, listener, _, repo, _ := newEnv(t)
	ctx := context.Background()

	_, _ = svc.SeedCompany(ctx, "Day Co", "https://dayco.wd5.myworkdayjobs.com/en-US/Careers", atsenum.WORKDAY, "dayco.wd5/Careers", "MNC")
	company, _ := repo.CompanyRepository.GetByBoard(ctx, atsenum.WORKDAY, "dayco.wd5/Careers", nil)

	// first crawl: both jobs are new, read in full
	incremental.records = []source.JobRecord{record("a", "Backend Engineer", "Go and Kafka"), record("b", "SRE", "Kubernetes")}
	must(t, svc.CrawlCompany(ctx, company.ID, false))
	if len(listener.ids) != 2 {
		t.Fatalf("first crawl reported %d jobs", len(listener.ids))
	}

	// second crawl: the board only lists them (no description), plus a third it couldn't read yet
	listener.ids = nil
	incremental.records = []source.JobRecord{
		{ExternalId: "a", Title: "Backend Engineer", KeepStoredDetails: true},
		{ExternalId: "b", Title: "SRE", KeepStoredDetails: true},
		{ExternalId: "c", Title: "Data Engineer", KeepStoredDetails: true}, // not stored: skipped until read
	}
	must(t, svc.CrawlCompany(ctx, company.ID, false))

	if !incremental.known["a"] || !incremental.known["b"] || len(incremental.known) != 2 {
		t.Errorf("known ids passed to the board = %v", incremental.known)
	}
	if len(listener.ids) != 0 {
		t.Errorf("unchanged jobs reported as changed: %v", listener.ids)
	}

	// third crawl: one job was renamed, so it is saved; its details must survive that
	incremental.records = []source.JobRecord{
		{ExternalId: "a", Title: "Backend Engineer II", KeepStoredDetails: true},
		{ExternalId: "b", KeepStoredDetails: true}, // a sitemap has no titles: the stored one stays
	}
	must(t, svc.CrawlCompany(ctx, company.ID, false))
	if len(listener.ids) != 1 {
		t.Errorf("the renamed job should be reported once, got %v", listener.ids)
	}

	ids := []string{}
	slim, _ := repo.JobRepository.GetAllByCompanyId(ctx, company.ID, nil)
	for _, j := range slim {
		ids = append(ids, j.ID)
	}
	jobs, _ := repo.JobRepository.GetByIds(ctx, ids, nil)
	if len(jobs) != 2 {
		t.Fatalf("jobs = %d, want 2", len(jobs))
	}
	for _, j := range jobs {
		if j.Title == "" || j.JdText == "" || j.Status != jobstatusenum.OPEN || len(j.Locations) == 0 || j.PostedAt == nil {
			t.Errorf("job %s (%s) lost its stored details: jd %q locations %v", j.ExternalId, j.Title, j.JdText, j.Locations)
		}
	}
}

func must(t *testing.T, err httperror.AppError) {
	t.Helper()
	if err != nil {
		t.Fatal(err.Message)
	}
}

// Workday ids are page paths and can be long: a crawl must still save them.
func TestCrawlSavesLongJobIds(t *testing.T) {
	svc, _, _, _, repo, _ := newEnv(t)
	ctx := context.Background()

	_, _ = svc.SeedCompany(ctx, "Long Co", "https://longco.wd5.myworkdayjobs.com/en-US/Careers", atsenum.WORKDAY, "longco.wd5/Careers", "MNC")
	company, _ := repo.CompanyRepository.GetByBoard(ctx, atsenum.WORKDAY, "longco.wd5/Careers", nil)

	longId := "/job/Bengaluru-Karnataka-India/" + strings.Repeat("Senior-Software-Engineer-Platform-", 8) + "_JR2024858-1"
	incremental.records = []source.JobRecord{record(longId, "Senior Software Engineer", "Go and Kafka")}
	must(t, svc.CrawlCompany(ctx, company.ID, false))

	jobs, _ := repo.JobRepository.GetAllByCompanyId(ctx, company.ID, nil)
	if len(jobs) != 1 || jobs[0].ExternalId != longId {
		t.Fatalf("stored jobs = %d, want the %d-character id saved", len(jobs), len(longId))
	}
}

func TestWorkdayCrawlsAreSpacedOutAndLessOften(t *testing.T) {
	svc, _, _, q, _, tx := newEnv(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return now }
	svc.settings.PacedATS = []atsenum.ATS{atsenum.WORKDAY}
	svc.settings.PacedInterval = 12 * time.Hour
	svc.settings.PacedSpacing = 4 * time.Minute
	svc.settings.DueBatchSize = 100000 // the test database may hold many other due companies

	add := func(ats atsenum.ATS, checkedHoursAgo int) string {
		token := entity.NewID()
		c := entity.Company{
			Name: "Paced " + token, Slug: "paced-" + token, CareersURL: "https://x", ATS: ats, BoardToken: &token, IsActive: true,
			CrawlStatus: crawlstatusenum.OK,
		}
		if checkedHoursAgo > 0 {
			at := now.Add(-time.Duration(checkedHoursAgo) * time.Hour)
			c.LastCheckedAt = &at
		}
		if err := tx.Create(&c).Error; err != nil {
			t.Fatal(err)
		}
		return c.ID
	}

	wdRecent := add(atsenum.WORKDAY, 7) // due by the 6h interval, not by Workday's 12h
	wdA := add(atsenum.WORKDAY, 13)
	wdB := add(atsenum.WORKDAY, 0) // never crawled
	gh := add(atsenum.GREENHOUSE, 7)

	if _, err := svc.QueueDueCrawls(ctx); err != nil {
		t.Fatal(err.Message)
	}

	at := map[string]time.Time{}
	for i, j := range q.Jobs {
		if args, ok := j.(queue.CrawlCompanyArgs); ok {
			at[args.CompanyId] = q.Opts[i].ScheduledAt
		}
	}

	if _, queued := at[wdRecent]; queued {
		t.Error("a Workday company checked 7 hours ago must wait for its 12 hour interval")
	}
	if a, ok := at[gh]; !ok || !a.IsZero() {
		t.Errorf("other boards are queued at once on their 6 hour interval: %v %v", a, ok)
	}
	first, second := at[wdB], at[wdA]
	if first.IsZero() || second.IsZero() || !first.Before(second) {
		t.Fatalf("Workday crawls should be queued with start times, never-crawled first: %v %v", first, second)
	}
	// every Workday crawl (the test database may hold others) starts on its own 4 minute slot
	seen := map[time.Time]bool{}
	for i, j := range q.Jobs {
		args, ok := j.(queue.CrawlCompanyArgs)
		if !ok || args.CompanyId == gh || q.Opts[i].ScheduledAt.IsZero() {
			continue
		}
		start := q.Opts[i].ScheduledAt
		if seen[start] || start.Sub(now)%(4*time.Minute) != 0 {
			t.Errorf("start %v is not a free 4 minute slot", start)
		}
		seen[start] = true
	}
}
