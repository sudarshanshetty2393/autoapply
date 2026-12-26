package worker

import (
	"context"
	"time"

	"github.com/riverqueue/river"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/company"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
)

// CrawlDueCompaniesWorker runs periodically and queues a crawl per company that is due.
type CrawlDueCompaniesWorker struct {
	river.WorkerDefaults[queue.CrawlDueCompaniesArgs]
	companyService company.CompanyService
}

func (w *CrawlDueCompaniesWorker) Work(ctx context.Context, _ *river.Job[queue.CrawlDueCompaniesArgs]) error {
	_, err := w.companyService.QueueDueCrawls(ctx)
	return asError(err)
}

// ReadJobFactsWorker reads the facts of stored jobs that have none yet.
type ReadJobFactsWorker struct {
	river.WorkerDefaults[queue.ReadJobFactsArgs]
	companyService company.CompanyService
}

func (w *ReadJobFactsWorker) Work(ctx context.Context, _ *river.Job[queue.ReadJobFactsArgs]) error {
	_, err := w.companyService.ReadMissingFacts(ctx)
	return asError(err)
}

// CrawlCompanyWorker fetches one company's job board.
type CrawlCompanyWorker struct {
	river.WorkerDefaults[queue.CrawlCompanyArgs]
	companyService company.CompanyService
	timeout        time.Duration
}

// Timeout: a big Workday site is read one page per second, longer than the default job timeout.
func (w *CrawlCompanyWorker) Timeout(*river.Job[queue.CrawlCompanyArgs]) time.Duration {
	return w.timeout
}

func (w *CrawlCompanyWorker) Work(ctx context.Context, job *river.Job[queue.CrawlCompanyArgs]) error {
	final := job.Attempt >= job.MaxAttempts
	return asError(w.companyService.CrawlCompany(ctx, job.Args.CompanyId, final))
}

// DetectCompanyWorker finds a newly added company's job board and sets its apply mode.
type DetectCompanyWorker struct {
	river.WorkerDefaults[queue.DetectCompanyArgs]
	companyService company.CompanyService
}

func (w *DetectCompanyWorker) Work(ctx context.Context, job *river.Job[queue.DetectCompanyArgs]) error {
	final := job.Attempt >= job.MaxAttempts
	return asError(w.companyService.DetectCompany(ctx, job.Args.CompanyId, final))
}

// RecheckApplyModesWorker switches companies between AUTO and MANUAL as form handlers come and go (periodic).
type RecheckApplyModesWorker struct {
	river.WorkerDefaults[queue.RecheckApplyModesArgs]
	companyService company.CompanyService
}

func (w *RecheckApplyModesWorker) Work(ctx context.Context, _ *river.Job[queue.RecheckApplyModesArgs]) error {
	_, err := w.companyService.RecheckApplyModes(ctx)
	return asError(err)
}
