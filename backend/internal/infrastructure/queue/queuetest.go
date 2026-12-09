package queue

import (
	"context"
	"sync"

	"github.com/riverqueue/river"
	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
)

// RecordingQueue is a JobQueue for tests that remembers what was queued.
type RecordingQueue struct {
	mu   sync.Mutex
	Jobs []river.JobArgs
	Opts []*river.InsertOpts // the options each job was queued with, in the same order
}

func (r *RecordingQueue) Enqueue(_ context.Context, args river.JobArgs, opts *river.InsertOpts, _ *gorm.DB) httperror.AppError {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.Jobs = append(r.Jobs, args)
	r.Opts = append(r.Opts, opts)

	return nil
}

func (r *RecordingQueue) Kinds() []string {
	r.mu.Lock()
	defer r.mu.Unlock()

	kinds := make([]string, 0, len(r.Jobs))
	for _, j := range r.Jobs {
		kinds = append(kinds, j.Kind())
	}

	return kinds
}
