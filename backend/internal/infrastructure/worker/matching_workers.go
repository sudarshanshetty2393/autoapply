package worker

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/matching"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
)

// AnalyzeJobWorker reads one JD; when every LLM is rate-limited the job waits (snooze) instead of failing.
type AnalyzeJobWorker struct {
	river.WorkerDefaults[queue.AnalyzeJobArgs]
	matchingService matching.MatchingService
}

func (w *AnalyzeJobWorker) Work(ctx context.Context, job *river.Job[queue.AnalyzeJobArgs]) error {
	err := w.matchingService.AnalyzeJob(ctx, job.Args.JobId)
	if wait, limited := matching.IsRateLimited(err); limited {
		logger.GetLogger().InfoCtx(ctx, "llm busy; analysing job %s again in %s", job.Args.JobId, wait)
		return river.JobSnooze(wait)
	}

	return err
}

// FitReviewWorker has the AI review one resume against one job; when every LLM is busy it waits (snooze).
type FitReviewWorker struct {
	river.WorkerDefaults[queue.FitReviewArgs]
	matchingService matching.MatchingService
}

func (w *FitReviewWorker) Work(ctx context.Context, job *river.Job[queue.FitReviewArgs]) error {
	err := w.matchingService.ReviewFit(ctx, job.Args)
	if wait, limited := matching.IsRateLimited(err); limited {
		logger.GetLogger().InfoCtx(ctx, "llm busy; reviewing job %s for user %s again in %s", job.Args.JobId, job.Args.UserId, wait)
		return river.JobSnooze(wait)
	}

	return err
}

// ReviewBestWorker queues the AI reviews of one user's best matches.
type ReviewBestWorker struct {
	river.WorkerDefaults[queue.ReviewBestArgs]
	matchingService matching.MatchingService
}

func (w *ReviewBestWorker) Work(ctx context.Context, job *river.Job[queue.ReviewBestArgs]) error {
	return asError(w.matchingService.ReviewBest(ctx, job.Args.UserId))
}

type MatchJobsWorker struct {
	river.WorkerDefaults[queue.MatchJobsArgs]
	matchingService matching.MatchingService
}

func (w *MatchJobsWorker) Work(ctx context.Context, job *river.Job[queue.MatchJobsArgs]) error {
	return asError(w.matchingService.MatchJobs(ctx, job.Args.JobIds, job.Args.UserId))
}

type RematchUserWorker struct {
	river.WorkerDefaults[queue.RematchUserArgs]
	matchingService matching.MatchingService
}

func (w *RematchUserWorker) Work(ctx context.Context, job *river.Job[queue.RematchUserArgs]) error {
	return asError(w.matchingService.RematchUser(ctx, job.Args.UserId))
}
