package worker

import (
	"context"
	"fmt"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/errorreport"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

// errorHandler reports failed and panicking jobs to Sentry. Only a job's last failure is
// reported, so retries that later succeed don't make noise.
type errorHandler struct{}

func (errorHandler) HandleError(ctx context.Context, job *rivertype.JobRow, err error) *river.ErrorHandlerResult {
	if job.Attempt >= job.MaxAttempts {
		errorreport.Capture(ctx, err, jobTags(job))
	}

	return nil
}

func (errorHandler) HandlePanic(ctx context.Context, job *rivertype.JobRow, panicVal any, trace string) *river.ErrorHandlerResult {
	logger.GetLogger().ErrorCtx(ctx, "job %s (%d) panicked: %v\n%s", job.Kind, job.ID, panicVal, trace)
	errorreport.Capture(ctx, fmt.Errorf("job %s panicked: %v", job.Kind, panicVal), jobTags(job))

	return nil
}

func jobTags(job *rivertype.JobRow) map[string]string {
	return map[string]string{"job_kind": job.Kind, "job_id": fmt.Sprint(job.ID), "attempt": fmt.Sprint(job.Attempt)}
}
