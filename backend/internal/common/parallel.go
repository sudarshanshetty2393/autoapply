package common

import (
	"sync"
	"sync/atomic"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
)

// Parallel runs independent lookups at the same time and keeps the first error.
// Each database round trip to a remote Postgres costs a few hundred ms, so endpoints that
// gather many counts (dashboard, onboarding) run them side by side.
//
// Tests run every query inside one rolled-back transaction, which is a single connection that
// can't run queries concurrently, so testutil turns on RunSequentially.
type Parallel struct {
	wg  sync.WaitGroup
	mu  sync.Mutex
	err httperror.AppError
}

// RunSequentially makes every Parallel run its functions one by one (set by testutil).
var RunSequentially atomic.Bool

func (p *Parallel) Go(f func() httperror.AppError) {
	if RunSequentially.Load() {
		p.keep(f())
		return
	}

	p.wg.Add(1)
	go func() {
		defer p.wg.Done()
		p.keep(f())
	}()
}

func (p *Parallel) keep(err httperror.AppError) {
	if err == nil {
		return
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	if p.err == nil {
		p.err = err
	}
}

// Wait blocks until every function has returned, then gives the first error (or nil).
func (p *Parallel) Wait() httperror.AppError {
	p.wg.Wait()
	return p.err
}
