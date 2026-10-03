package queue

import (
	"context"
	"database/sql"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverdatabasesql"
	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
)

// JobQueue adds background jobs. Pass the GORM transaction as db so the job is
// committed (or rolled back) together with the data change that caused it.
type JobQueue interface {
	Enqueue(ctx context.Context, args river.JobArgs, opts *river.InsertOpts, db *gorm.DB) httperror.AppError
}

type riverQueue struct {
	DB     *gorm.DB
	client *river.Client[*sql.Tx]
}

// NewJobQueue builds an insert-only River client on the app's database/sql pool.
func NewJobQueue(db *gorm.DB) (JobQueue, error) {
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	client, err := river.NewClient(riverdatabasesql.New(sqlDB), &river.Config{})
	if err != nil {
		return nil, err
	}

	return &riverQueue{DB: db, client: client}, nil
}

func (q *riverQueue) Enqueue(ctx context.Context, args river.JobArgs, opts *river.InsertOpts, db *gorm.DB) httperror.AppError {
	log := logger.GetLogger()

	var err error

	if sqlTx, ok := txOf(db); ok {
		_, err = q.client.InsertTx(ctx, sqlTx, args, opts)
	} else {
		_, err = q.client.Insert(ctx, args, opts)
	}

	if err != nil {
		log.ErrorCtx(ctx, "queueing job %s failed: %v", args.Kind(), err)
		return httperror.NewHTTPError(httperror.INTERNAL_SERVER_ERROR, "queueing background job failed")
	}

	return nil
}

// txOf returns the *sql.Tx behind a GORM transaction, if db is one.
func txOf(db *gorm.DB) (*sql.Tx, bool) {
	if db == nil || db.Statement == nil {
		return nil, false
	}

	sqlTx, ok := db.Statement.ConnPool.(*sql.Tx)

	return sqlTx, ok
}
