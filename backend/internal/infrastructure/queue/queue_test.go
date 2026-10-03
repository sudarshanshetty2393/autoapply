package queue_test

import (
	"context"
	"testing"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/testutil"
)

func countJobs(t *testing.T, db *gorm.DB, versionId string) int64 {
	t.Helper()

	var n int64
	db.Raw("SELECT count(*) FROM river_job WHERE kind = ? AND args->>'versionId' = ?", queue.KindExtractResumeText, versionId).Scan(&n)

	return n
}

func TestEnqueueFollowsTransaction(t *testing.T) {
	tx := testutil.TxDB(t)
	q, err := queue.NewJobQueue(testutil.BaseDB(t))
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	transactor := repository.NewTransactor(tx)

	// committed (inside the outer test transaction): job visible
	err2 := transactor.WithTransaction(ctx, func(inner *gorm.DB) httperror.AppError {
		return q.Enqueue(ctx, queue.ExtractResumeTextArgs{VersionId: "KEEP"}, nil, inner)
	})
	if err2 != nil {
		t.Fatal(err2)
	}

	if n := countJobs(t, tx, "KEEP"); n != 1 {
		t.Errorf("jobs after commit = %d, want 1", n)
	}

	// rolled back: the job disappears with the data change
	_ = transactor.WithTransaction(ctx, func(inner *gorm.DB) httperror.AppError {
		if err := q.Enqueue(ctx, queue.ExtractResumeTextArgs{VersionId: "DROP"}, nil, inner); err != nil {
			return err
		}
		return httperror.NewHTTPError(httperror.CONFLICT, "fail on purpose")
	})

	if n := countJobs(t, tx, "DROP"); n != 0 {
		t.Errorf("jobs after rollback = %d, want 0", n)
	}
}
