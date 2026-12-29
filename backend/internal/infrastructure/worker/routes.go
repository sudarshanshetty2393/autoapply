package worker

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/sudarshanshetty2393/autoapply/backend/internal"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/account"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/apply"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/discover"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/notification"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/payment"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/resume"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/tailor"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/writer"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
)

// LoadWorkers registers one River worker per job kind, like appserver.LoadRoutes does for HTTP.
func LoadWorkers(workers *river.Workers, s internal.Services) {
	river.AddWorker(workers, &ExtractResumeTextWorker{resumeService: s.ResumeService})
	river.AddWorker(workers, &RenderResumeWorker{resumeService: s.ResumeService})
	river.AddWorker(workers, &RenderTailoredWorker{tailorService: s.TailorService, applyService: s.ApplyService})
	river.AddWorker(workers, &PrintWrittenWorker{writerService: s.WriterService})
	river.AddWorker(workers, &DescribeResumesWorker{resumeService: s.ResumeService})
	river.AddWorker(workers, &CrawlDueCompaniesWorker{companyService: s.CompanyService})
	river.AddWorker(workers, &CrawlCompanyWorker{companyService: s.CompanyService, timeout: s.CrawlJobTimeout})
	river.AddWorker(workers, &ReadJobFactsWorker{companyService: s.CompanyService})
	river.AddWorker(workers, &DetectCompanyWorker{companyService: s.CompanyService})
	river.AddWorker(workers, &RecheckApplyModesWorker{companyService: s.CompanyService})
	river.AddWorker(workers, &AnalyzeJobWorker{matchingService: s.MatchingService})
	river.AddWorker(workers, &FitReviewWorker{matchingService: s.MatchingService})
	river.AddWorker(workers, &ReviewBestWorker{matchingService: s.MatchingService})
	river.AddWorker(workers, &MatchJobsWorker{matchingService: s.MatchingService})
	river.AddWorker(workers, &RematchUserWorker{matchingService: s.MatchingService})
	river.AddWorker(workers, &ApplyNextWorker{applyService: s.ApplyService})
	river.AddWorker(workers, &ApplyJobWorker{applyService: s.ApplyService, timeout: s.ApplyJobTimeout})
	river.AddWorker(workers, &ApplyNowWorker{applyService: s.ApplyService, timeout: s.ApplyJobTimeout})
	river.AddWorker(workers, &NotifyWorker{notificationService: s.NotificationService})
	river.AddWorker(workers, &DailySummaryWorker{notificationService: s.NotificationService})
	river.AddWorker(workers, &FollowAlertsWorker{discoverService: s.DiscoverService, notificationService: s.NotificationService})
	river.AddWorker(workers, &DeleteFilesWorker{accountService: s.AccountService})
	river.AddWorker(workers, &SettlePaymentsWorker{paymentService: s.PaymentService})
	river.AddWorker(workers, &CleanupWorker{maintenanceService: s.MaintenanceService})
}

// DeleteFilesWorker removes the stored files of a deleted account.
type DeleteFilesWorker struct {
	river.WorkerDefaults[queue.DeleteFilesArgs]
	accountService account.AccountService
}

func (w *DeleteFilesWorker) Work(ctx context.Context, job *river.Job[queue.DeleteFilesArgs]) error {
	return asError(w.accountService.DeleteFiles(ctx, job.Args.Keys))
}

// SettlePaymentsWorker finishes payments whose result never came and reminds users whose plan ends soon.
type SettlePaymentsWorker struct {
	river.WorkerDefaults[queue.SettlePaymentsArgs]
	paymentService payment.PaymentService
}

func (w *SettlePaymentsWorker) Work(ctx context.Context, _ *river.Job[queue.SettlePaymentsArgs]) error {
	return asError(w.paymentService.Settle(ctx))
}

// FollowAlertsWorker sends new fitting jobs at followed companies.
type FollowAlertsWorker struct {
	river.WorkerDefaults[queue.FollowAlertsArgs]
	discoverService     discover.DiscoverService
	notificationService notification.NotificationService
}

func (w *FollowAlertsWorker) Work(ctx context.Context, _ *river.Job[queue.FollowAlertsArgs]) error {
	return asError(w.discoverService.SendFollowAlerts(ctx, w.notificationService))
}

// DescribeResumesWorker has the AI read resumes it hasn't read yet.
type DescribeResumesWorker struct {
	river.WorkerDefaults[queue.DescribeResumesArgs]
	resumeService resume.ResumeService
}

func (w *DescribeResumesWorker) Work(ctx context.Context, _ *river.Job[queue.DescribeResumesArgs]) error {
	_, err := w.resumeService.DescribeMissing(ctx)
	return asError(err)
}

// ExtractResumeTextWorker reads text out of a confirmed resume version.
type ExtractResumeTextWorker struct {
	river.WorkerDefaults[queue.ExtractResumeTextArgs]
	resumeService resume.ResumeService
}

func (w *ExtractResumeTextWorker) Work(ctx context.Context, job *river.Job[queue.ExtractResumeTextArgs]) error {
	final := job.Attempt >= job.MaxAttempts
	return asError(w.resumeService.ExtractText(ctx, job.Args.VersionId, final))
}

// RenderResumeWorker prints a resume built in the builder to PDF.
type RenderResumeWorker struct {
	river.WorkerDefaults[queue.RenderResumeArgs]
	resumeService resume.ResumeService
}

func (w *RenderResumeWorker) Work(ctx context.Context, job *river.Job[queue.RenderResumeArgs]) error {
	final := job.Attempt >= job.MaxAttempts
	return asError(w.resumeService.RenderVersion(ctx, job.Args.VersionId, job.Args.Template, final))
}

// RenderTailoredWorker prints a resume tailored for one match, after the user approved it.
type RenderTailoredWorker struct {
	river.WorkerDefaults[queue.RenderTailoredArgs]
	tailorService tailor.TailorService
	applyService  apply.ApplyService
}

func (w *RenderTailoredWorker) Work(ctx context.Context, job *river.Job[queue.RenderTailoredArgs]) error {
	final := job.Attempt >= job.MaxAttempts
	if err := w.tailorService.Print(ctx, job.Args.UserId, job.Args.MatchId, final); err != nil {
		return asError(err)
	}

	return asError(w.applyService.ListApproved(ctx, job.Args.UserId, job.Args.MatchId))
}

// PrintWrittenWorker prints a resume from the resume writer.
type PrintWrittenWorker struct {
	river.WorkerDefaults[queue.PrintWrittenArgs]
	writerService writer.WriterService
}

func (w *PrintWrittenWorker) Work(ctx context.Context, job *river.Job[queue.PrintWrittenArgs]) error {
	return asError(w.writerService.Print(ctx, job.Args.UserId, job.Args.DocId, job.Attempt >= job.MaxAttempts))
}

// asError turns an AppError into a plain error for River (nil stays nil).
func asError(err httperror.AppError) error {
	if err == nil {
		return nil
	}

	return (*httperror.HTTPError)(err)
}
