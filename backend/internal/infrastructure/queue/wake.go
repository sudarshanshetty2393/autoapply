package queue

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/riverqueue/river"
	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

const (
	wakeTimeout = 3 * time.Second
	// wakeEvery: at most one wake-up call this often; the worker drains the whole queue once it's up
	wakeEvery = 5 * time.Second
)

// wakingQueue tells the worker (WORKER_WAKEURL) when work is queued, so it starts a burst at once instead of at the
// next one. The call is fire-and-forget: a missed one only means the work waits for the next burst.
type wakingQueue struct {
	JobQueue
	url    string
	token  string
	client *http.Client

	mu   sync.Mutex
	last time.Time
}

// WithWakeUps wraps q so queueing work wakes the worker; an empty url returns q unchanged.
func WithWakeUps(q JobQueue, url string, token string) JobQueue {
	if url == "" {
		return q
	}

	return &wakingQueue{JobQueue: q, url: url, token: token, client: &http.Client{Timeout: wakeTimeout}}
}

func (q *wakingQueue) Enqueue(ctx context.Context, args river.JobArgs, opts *river.InsertOpts, db *gorm.DB) httperror.AppError {
	if err := q.JobQueue.Enqueue(ctx, args, opts, db); err != nil {
		return err
	}

	q.mu.Lock()
	due := time.Since(q.last) >= wakeEvery
	if due {
		q.last = time.Now()
	}
	q.mu.Unlock()

	if due {
		// after a short delay, so a job queued inside a transaction is committed when the worker looks
		go q.wake(context.WithoutCancel(ctx))
	}

	return nil
}

func (q *wakingQueue) wake(ctx context.Context) {
	time.Sleep(time.Second)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, q.url, http.NoBody)
	if err != nil {
		return
	}
	if q.token != "" {
		req.Header.Set("X-Wake-Token", q.token)
	}

	resp, err := q.client.Do(req)
	if err != nil {
		logger.GetLogger().Warnf("waking the worker failed: %v", err)
		return
	}
	_ = resp.Body.Close()
}
