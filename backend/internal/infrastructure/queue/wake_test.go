package queue

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestQueueingWakesTheWorkerAtMostEveryFewSeconds(t *testing.T) {
	var calls atomic.Int32
	var token atomic.Value
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		token.Store(r.Header.Get("X-Wake-Token"))
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	inner := &RecordingQueue{}
	q := WithWakeUps(inner, srv.URL, "s3cret")
	for range 3 {
		if err := q.Enqueue(context.Background(), CleanupArgs{}, nil, nil); err != nil {
			t.Fatal(err.Message)
		}
	}

	end := time.Now().Add(3 * time.Second)
	for calls.Load() == 0 && time.Now().Before(end) {
		time.Sleep(10 * time.Millisecond)
	}
	time.Sleep(100 * time.Millisecond)

	if len(inner.Kinds()) != 3 {
		t.Errorf("every job is queued: %v", inner.Kinds())
	}
	if calls.Load() != 1 || token.Load() != "s3cret" {
		t.Errorf("wake-up calls %d (token %v); want one with the token", calls.Load(), token.Load())
	}
}

func TestNoWakeURLLeavesTheQueueAsItIs(t *testing.T) {
	inner := &RecordingQueue{}
	if q := WithWakeUps(inner, "", ""); q != JobQueue(inner) {
		t.Error("without a wake URL the queue is unchanged")
	}
}
