package worker

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
)

// burstSettings come from WORKER_* env settings.
type burstSettings struct {
	Every time.Duration // between bursts (WORKER_BURSTMINUTES)
	Idle  time.Duration // a burst ends once nothing has been due this long (WORKER_IDLESECONDS)
	Check time.Duration // how often a running burst looks for work
}

// runner starts the job processing for one burst and returns a function that stops it and closes every database
// connection it opened.
type runner func(ctx context.Context) (stop func(), err error)

// runBursts works in bursts so a database billed by awake time (Neon) can sleep: each burst starts the job
// processing, queues the scheduled jobs that are due, works until nothing has been due for a while, then stops
// and closes its connections. It sleeps until the next burst or a wake-up call (people's own actions).
func runBursts(ctx context.Context, d burstDeps, wake <-chan struct{}, s burstSettings) {
	lg := logger.GetLogger()
	for {
		began := time.Now()
		stop, err := d.start(ctx)
		if err != nil {
			lg.Errorf("worker burst could not start: %v", err)
		} else {
			work(ctx, d, s)
			stop()
			lg.Infof("worker burst done after %s; sleeping up to %s", time.Since(began).Round(time.Second), s.Every)
		}

		select {
		case <-ctx.Done():
			return
		case <-time.After(s.Every):
		case <-wake:
			lg.Infof("worker woken by a request")
		}
	}
}

// burstDeps are what a burst needs: starting the job processing, telling whether work is due, and queueing the
// scheduled jobs whose time has come.
type burstDeps struct {
	start    runner
	busy     func(ctx context.Context) bool
	queueDue func(ctx context.Context, now time.Time)
}

// work keeps a burst going while there is something to do.
func work(ctx context.Context, d burstDeps, s burstSettings) {
	d.queueDue(ctx, time.Now())

	idleSince := time.Time{}
	tick := time.NewTicker(s.Check)
	defer tick.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case now := <-tick.C:
			d.queueDue(ctx, now)
			if d.busy(ctx) {
				idleSince = time.Time{}
				continue
			}
			if idleSince.IsZero() {
				idleSince = now
			}
			if now.Sub(idleSince) >= s.Idle {
				return
			}
		}
	}
}

// queueDue queues each scheduled job whose interval has passed since it last ran, and notes that it ran.
func queueDue(ctx context.Context, runs repository.PeriodicRunRepository, jobs queue.JobQueue, specs []periodicSpec, now time.Time) {
	last, err := runs.LastRuns(ctx, nil)
	if err != nil {
		return
	}

	for _, spec := range specs {
		if at, ok := last[spec.kind]; ok && now.Sub(at) < spec.interval {
			continue
		}
		args, opts := spec.args()
		if err := jobs.Enqueue(ctx, args, opts, nil); err != nil {
			logger.GetLogger().Errorf("queueing scheduled %s failed: %s", spec.kind, err.Message)
			continue
		}
		_ = runs.Touch(ctx, spec.kind, now, nil)
	}
}

// busy: a job is waiting, running, or due within stayAwake (bot applications are spaced a few minutes apart).
func busy(ctx context.Context, db *gorm.DB, stayAwake time.Duration) bool {
	var n int64
	err := db.WithContext(ctx).Raw(`SELECT count(*) FROM river_job WHERE state IN ('available', 'running')
		OR (state IN ('scheduled', 'retryable') AND scheduled_at <= ?)`, time.Now().Add(stayAwake)).Scan(&n).Error
	if err != nil {
		logger.GetLogger().Errorf("checking for work failed: %v", err)
		return true // when in doubt keep going; the next check decides
	}

	return n > 0
}
