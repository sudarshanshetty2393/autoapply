package common

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
)

func TestParallelRunsTogetherAndKeepsTheFirstError(t *testing.T) {
	RunSequentially.Store(false)
	var p Parallel
	var done atomic.Int32
	start := time.Now()
	for range 4 {
		p.Go(func() httperror.AppError {
			time.Sleep(50 * time.Millisecond)
			done.Add(1)
			return nil
		})
	}
	p.Go(func() httperror.AppError { return httperror.NewHTTPError(httperror.BAD_REQUEST, "boom") })
	err := p.Wait()

	if done.Load() != 4 || err == nil || err.Message != "boom" {
		t.Fatalf("done %d, err %v", done.Load(), err)
	}
	if time.Since(start) > 150*time.Millisecond {
		t.Fatalf("took %s: the functions didn't run side by side", time.Since(start))
	}
}
