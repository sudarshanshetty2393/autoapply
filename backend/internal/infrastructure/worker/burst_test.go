package worker

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/riverqueue/river"
	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
)

func TestBurstsWorkUntilIdleThenSleepUntilWokenOrDue(t *testing.T) {
	var started, stopped, scheduled atomic.Int32
	var busyUntil atomic.Int64
	busyUntil.Store(time.Now().Add(80 * time.Millisecond).UnixNano())

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	wake := make(chan struct{}, 1)

	done := make(chan struct{})
	go func() {
		runBursts(ctx, burstDeps{
			start: func(context.Context) (func(), error) {
				started.Add(1)
				return func() { stopped.Add(1) }, nil
			},
			busy:     func(context.Context) bool { return time.Now().UnixNano() < busyUntil.Load() },
			queueDue: func(context.Context, time.Time) { scheduled.Add(1) },
		}, wake, burstSettings{Every: time.Hour, Idle: 40 * time.Millisecond, Check: 10 * time.Millisecond})
		close(done)
	}()

	// the first burst works while busy, then idles out and stops (closing its connections)
	waitFor(t, func() bool { return stopped.Load() == 1 })
	if started.Load() != 1 || scheduled.Load() < 2 {
		t.Fatalf("started %d, schedule checks %d", started.Load(), scheduled.Load())
	}

	// asleep: no second burst until woken (the next burst is an hour away)
	time.Sleep(60 * time.Millisecond)
	if started.Load() != 1 {
		t.Fatal("a sleeping worker must not start a burst on its own before its time")
	}

	wake <- struct{}{}
	waitFor(t, func() bool { return started.Load() == 2 && stopped.Load() == 2 })

	cancel()
	<-done
}

func TestQueueDueRunsEachScheduleOnlyWhenItsTimeHasCome(t *testing.T) {
	runs := &fakeRuns{last: map[string]time.Time{}}
	q := &queue.RecordingQueue{}
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	specs := []periodicSpec{
		{"crawl", time.Hour, func() (river.JobArgs, *river.InsertOpts) { return queue.CrawlDueCompaniesArgs{}, nil }},
		{"cleanup", 24 * time.Hour, func() (river.JobArgs, *river.InsertOpts) { return queue.CleanupArgs{}, nil }},
	}
	runs.last["cleanup"] = now.Add(-2 * time.Hour)

	queueDue(context.Background(), runs, q, specs, now)
	if kinds := q.Kinds(); len(kinds) != 1 || kinds[0] != queue.KindCrawlDueCompanies {
		t.Fatalf("queued %v; want only the never-run crawl (cleanup ran 2h ago, every 24h)", kinds)
	}

	queueDue(context.Background(), runs, q, specs, now.Add(30*time.Minute))
	if len(q.Kinds()) != 1 {
		t.Fatalf("queued %v; the crawl ran 30 minutes ago and is due hourly", q.Kinds())
	}

	queueDue(context.Background(), runs, q, specs, now.Add(23*time.Hour))
	if len(q.Kinds()) != 3 {
		t.Fatalf("queued %v; both are due a day later", q.Kinds())
	}
}

func TestWakeListenerNeedsTheTokenAndNeverBlocks(t *testing.T) {
	wake := make(chan struct{}, 1)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	srv := httptest.NewServer(nil)
	srv.Close() // just to get a free address
	addr := srv.Listener.Addr().String()
	go serveWake(ctx, addr, "s3cret", wake)

	post := func(token string) int {
		var resp *http.Response
		var err error
		waitFor(t, func() bool {
			req, _ := http.NewRequest(http.MethodPost, "http://"+addr+"/wake", http.NoBody)
			if token != "" {
				req.Header.Set("X-Wake-Token", token)
			}
			resp, err = http.DefaultClient.Do(req)
			return err == nil
		})
		_ = resp.Body.Close()
		return resp.StatusCode
	}

	if code := post("wrong"); code != http.StatusUnauthorized {
		t.Errorf("wrong token: %d", code)
	}
	if code := post("s3cret"); code != http.StatusNoContent {
		t.Errorf("right token: %d", code)
	}
	if code := post("s3cret"); code != http.StatusNoContent { // a wake-up already waits: still answers at once
		t.Errorf("second wake: %d", code)
	}
	if len(wake) != 1 {
		t.Errorf("one wake-up waits, got %d", len(wake))
	}
}

type fakeRuns struct {
	mu   sync.Mutex
	last map[string]time.Time
}

func (f *fakeRuns) LastRuns(context.Context, *gorm.DB) (map[string]time.Time, httperror.AppError) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := map[string]time.Time{}
	for k, v := range f.last {
		out[k] = v
	}
	return out, nil
}

func (f *fakeRuns) Touch(_ context.Context, kind string, at time.Time, _ *gorm.DB) httperror.AppError {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.last[kind] = at
	return nil
}

func waitFor(t *testing.T, ok func() bool) {
	t.Helper()
	end := time.Now().Add(3 * time.Second)
	for !ok() {
		if time.Now().After(end) {
			t.Fatal("timed out")
		}
		time.Sleep(5 * time.Millisecond)
	}
}
