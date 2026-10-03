package company

import (
	"context"
	"fmt"
	"sort"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/crawlstatusenum"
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

func newEnv(t *testing.T) (*companyService, *fakeSource, *recordingListener, *queue.RecordingQueue, repository.Repository) {
	t.Helper()

	tx := testutil.TxDB(t)
	repo := repository.NewRepository(tx)
	src := &fakeSource{}
	listener := &recordingListener{}
	q := &queue.RecordingQueue{}

	svc := NewCompanyService(repo.CompanyRepository, repo.JobRepository, repo.Transactor, q,
		source.NewRegistryWith(nil, src), listener,
		Settings{Interval: 6 * time.Hour, MaxJobsPerCompany: 1000, MaxAttempts: 3, DueBatchSize: 100, DetectTimeout: 5 * time.Second}).(*companyService)

	return svc, src, listener, q, repo
}

func TestCrawlSyncsJobs(t *testing.T) {
	svc, src, listener, _, repo := newEnv(t)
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
	svc, src, _, _, repo := newEnv(t)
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
	if got.CrawlStatus != crawlstatusenum.FAILED || got.ConsecutiveFailures != 3 || got.LastError == nil {
		t.Errorf("company = %+v", got)
	}
}

func TestAddCompanyAndDueCrawls(t *testing.T) {
	svc, _, _, q, _ := newEnv(t)
	ctx := context.Background()
	tx := testutil.TxDB(t)
	user := testutil.CreateUser(t, tx, "company-adder@example.test")

	resp, err := svc.AddCompany(ctx, user.ID, AddCompanyRequest{CareersURL: "https://boards.greenhouse.io/new-test-co"})
	if err != nil {
		t.Fatal(err)
	}
	if !resp.Created || !resp.CrawlQueued || resp.Company.Name != "New Test Co" || resp.Company.ATS != atsenum.GREENHOUSE {
		t.Errorf("add = %+v", resp)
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
