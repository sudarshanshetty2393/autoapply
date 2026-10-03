package worker

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/maintenance"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/notification"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
)

// NotifyWorker sends one Telegram message; when Telegram says "slow down" the job waits (snooze).
type NotifyWorker struct {
	river.WorkerDefaults[queue.NotifyArgs]
	notificationService notification.NotificationService
}

func (w *NotifyWorker) Work(ctx context.Context, job *river.Job[queue.NotifyArgs]) error {
	retryAfter, err := w.notificationService.Send(ctx, job.Args.NotificationId, job.Attempt >= job.MaxAttempts)
	if retryAfter > 0 {
		logger.GetLogger().InfoCtx(ctx, "telegram rate limit; sending notification %s again in %s", job.Args.NotificationId, retryAfter)
		return river.JobSnooze(retryAfter)
	}

	return asError(err)
}

// DailySummaryWorker queues the daily summary for users whose summary hour has come.
type DailySummaryWorker struct {
	river.WorkerDefaults[queue.DailySummaryArgs]
	notificationService notification.NotificationService
}

func (w *DailySummaryWorker) Work(ctx context.Context, _ *river.Job[queue.DailySummaryArgs]) error {
	return asError(w.notificationService.SendDailySummaries(ctx))
}

// CleanupWorker deletes ended sessions, old alert logs and ended extension tokens.
type CleanupWorker struct {
	river.WorkerDefaults[queue.CleanupArgs]
	maintenanceService maintenance.MaintenanceService
}

func (w *CleanupWorker) Work(ctx context.Context, _ *river.Job[queue.CleanupArgs]) error {
	_, err := w.maintenanceService.Cleanup(ctx)
	return asError(err)
}
