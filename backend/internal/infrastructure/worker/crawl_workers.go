package worker

import (
	"context"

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

// CrawlCompanyWorker fetches one company's job board.
type CrawlCompanyWorker struct {
	river.WorkerDefaults[queue.CrawlCompanyArgs]
	companyService company.CompanyService
}

func (w *CrawlCompanyWorker) Work(ctx context.Context, job *river.Job[queue.CrawlCompanyArgs]) error {
	final := job.Attempt >= job.MaxAttempts
	return asError(w.companyService.CrawlCompany(ctx, job.Args.CompanyId, final))
}
