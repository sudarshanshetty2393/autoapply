package worker

import (
	"context"
	"time"

	"github.com/riverqueue/river"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/apply"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
)

// ApplyNextWorker is the periodic pacing job: it schedules each running user's next application.
type ApplyNextWorker struct {
	river.WorkerDefaults[queue.ApplyNextArgs]
	applyService apply.ApplyService
}

func (w *ApplyNextWorker) Work(ctx context.Context, _ *river.Job[queue.ApplyNextArgs]) error {
	return asError(w.applyService.Tick(ctx))
}

// ApplyJobWorker fills one scheduled application in the browser.
type ApplyJobWorker struct {
	river.WorkerDefaults[queue.ApplyJobArgs]
	applyService apply.ApplyService
	timeout      time.Duration
}

func (w *ApplyJobWorker) Timeout(*river.Job[queue.ApplyJobArgs]) time.Duration { return w.timeout }

func (w *ApplyJobWorker) Work(ctx context.Context, job *river.Job[queue.ApplyJobArgs]) error {
	return asError(w.applyService.RunAttempt(ctx, apply.AttemptRequest{
		UserId: job.Args.UserId, MatchId: job.Args.MatchId, Final: job.Attempt >= job.MaxAttempts,
	}))
}

// ApplyNowWorker runs a dry run the user asked for, or submits one job for real when they asked for that.
type ApplyNowWorker struct {
	river.WorkerDefaults[queue.ApplyNowArgs]
	applyService apply.ApplyService
	timeout      time.Duration
}

func (w *ApplyNowWorker) Timeout(*river.Job[queue.ApplyNowArgs]) time.Duration { return w.timeout }

func (w *ApplyNowWorker) Work(ctx context.Context, job *river.Job[queue.ApplyNowArgs]) error {
	return asError(w.applyService.RunAttempt(ctx, apply.AttemptRequest{
		UserId: job.Args.UserId, MatchId: job.Args.MatchId, Manual: true, Final: true, SubmitNow: job.Args.Submit,
	}))
}
