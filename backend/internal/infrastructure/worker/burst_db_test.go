package worker

import (
	"context"
	"testing"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/testutil"
)

func TestBusyCountsJobsDueSoonAndPeriodicRunsAreRemembered(t *testing.T) {
	tx := testutil.TxDB(t)
	ctx := context.Background()
	if err := tx.Exec("DELETE FROM river_job").Error; err != nil { // inside the test's transaction only
		t.Fatal(err)
	}

	if busy(ctx, tx, 5*time.Minute) {
		t.Fatal("an empty queue is not busy")
	}

	insert := func(state string, at time.Time) {
		if err := tx.Exec(`INSERT INTO river_job (args, kind, max_attempts, queue, state, scheduled_at, priority)
			VALUES ('{}', 'cleanup', 1, 'default', ?, ?, 1)`, state, at).Error; err != nil {
			t.Fatal(err)
		}
	}
	insert("scheduled", time.Now().Add(time.Hour))
	if busy(ctx, tx, 5*time.Minute) {
		t.Error("a job due in an hour lets the burst end")
	}
	insert("scheduled", time.Now().Add(2*time.Minute))
	if !busy(ctx, tx, 5*time.Minute) {
		t.Error("a job due in 2 minutes keeps the burst going")
	}

	runs := repository.NewPeriodicRunRepository(tx)
	at := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	if err := runs.Touch(ctx, "cleanup", at, nil); err != nil {
		t.Fatal(err.Message)
	}
	if err := runs.Touch(ctx, "cleanup", at.Add(time.Hour), nil); err != nil {
		t.Fatal(err.Message)
	}
	last, err := runs.LastRuns(ctx, nil)
	if err != nil {
		t.Fatal(err.Message)
	}
	if !last["cleanup"].Equal(at.Add(time.Hour)) {
		t.Errorf("last run = %v, want the latest", last["cleanup"])
	}
}
