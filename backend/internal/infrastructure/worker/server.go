package worker

import (
	"context"
	"database/sql"
	"log"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverdatabasesql"

	"github.com/sudarshanshetty2393/autoapply/backend/internal"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/config"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/errorreport"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/storage"
)

// StartWorker runs the River job worker until SIGINT/SIGTERM, then lets running jobs finish.
func StartWorker() {
	// Load configuration
	c, err := config.NewConfig()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// Initiate logger
	logger.InitLogger()
	lg := logger.GetLogger()

	flushErrors := errorreport.Init(c, "worker")
	defer flushErrors()

	// Connect to the database using the configuration
	db := storage.ConnectPostgresDB(c.DB)
	defer storage.CloseDB()

	sqlDB, err := db.DB()
	if err != nil {
		lg.Errorf("failed to get database pool: %v", err)
		return
	}

	infraServices, err := internal.NewInfraServices(c, db)
	if err != nil {
		lg.Errorf("failed to set up infra services: %v", err)
		return
	}

	repo := repository.NewRepository(db)
	services := internal.NewServices(repo, infraServices)
	defer infraServices.BrowserPool.Close()

	workers := river.NewWorkers()
	LoadWorkers(workers, services)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go PollTelegram(ctx, infraServices.TelegramClient, services.NotificationService)

	startRiver := riverStarter(c, sqlDB, workers)

	if c.Worker.BurstMinutes <= 0 {
		stopRiver, err := startRiver(ctx, LoadPeriodicJobs(c))
		if err != nil {
			lg.Errorf("failed to start job worker: %v", err)
			return
		}
		lg.Infof("worker started: %d workers, polling every %ds", c.Worker.MaxWorkers, c.Worker.FetchPollSeconds)
		<-ctx.Done()
		lg.Infof("stopping worker, waiting up to %ds for running jobs", c.Worker.ShutdownSeconds)
		stopRiver()
		lg.Infof("worker stopped")
		return
	}

	wake := make(chan struct{}, 1)
	if c.Worker.WakeListen != "" {
		go serveWake(ctx, c.Worker.WakeListen, c.Worker.WakeToken, wake)
	}

	lg.Infof("worker works in bursts every %d minutes", c.Worker.BurstMinutes)
	specs := periodicSpecs(c)
	stayAwake := time.Duration(c.Worker.StayAwakeMinutes) * time.Minute
	runBursts(ctx, burstDeps{
		start: func(ctx context.Context) (func(), error) { return startRiver(ctx, nil) },
		busy:  func(ctx context.Context) bool { return busy(ctx, db, stayAwake) },
		queueDue: func(ctx context.Context, now time.Time) {
			queueDue(ctx, repo.PeriodicRunRepository, infraServices.JobQueue, specs, now)
		},
	}, wake, burstSettings{
		Every: time.Duration(c.Worker.BurstMinutes) * time.Minute,
		Idle:  time.Duration(c.Worker.IdleSeconds) * time.Second,
		Check: burstCheckEvery,
	})
	lg.Infof("worker stopped")
}

// burstCheckEvery: how often a running burst looks for work and due schedules.
const burstCheckEvery = 10 * time.Second

// riverStarter returns a function that starts job processing (with River's own schedule when periodic is set) and
// returns its stop, which also closes the database connections it used.
func riverStarter(c *config.Config, sqlDB *sql.DB, workers *river.Workers) func(context.Context, []*river.PeriodicJob) (func(), error) {
	lg := logger.GetLogger()

	return func(ctx context.Context, periodic []*river.PeriodicJob) (func(), error) {
		// pgx pool only for LISTEN/NOTIFY, so new jobs start without waiting for a poll
		listenerConfig, err := pgxpool.ParseConfig(storage.BuildDSN(c.DB))
		if err != nil {
			return nil, err
		}
		listenerConfig.MaxConns = int32(c.Worker.PgxMaxConns) //nolint:gosec // small configured value

		listenerPool, err := pgxpool.NewWithConfig(ctx, listenerConfig)
		if err != nil {
			return nil, err
		}

		client, err := river.NewClient(riverdatabasesql.NewWithPgxListener(sqlDB, listenerPool), &river.Config{
			Queues: map[string]river.QueueConfig{
				river.QueueDefault: {MaxWorkers: c.Worker.MaxWorkers},
				queue.QueueLLM:     {MaxWorkers: c.LLM.Workers},
				queue.QueueUser:    {MaxWorkers: c.Worker.UserWorkers},
				queue.QueueApply:   {MaxWorkers: c.Browser.MaxPages},
			},
			Workers:                     workers,
			PeriodicJobs:                periodic,
			FetchPollInterval:           time.Duration(c.Worker.FetchPollSeconds) * time.Second,
			JobTimeout:                  time.Duration(c.Worker.JobTimeoutSeconds) * time.Second,
			CompletedJobRetentionPeriod: time.Duration(c.Worker.CompletedJobsKeepHr) * time.Hour,
			Logger:                      logger.GetSlog(),
			ErrorHandler:                errorHandler{},
		})
		if err != nil {
			listenerPool.Close()
			return nil, err
		}

		if err := client.Start(ctx); err != nil {
			listenerPool.Close()
			return nil, err
		}

		return func() {
			stopCtx, cancel := context.WithTimeout(context.Background(), time.Duration(c.Worker.ShutdownSeconds)*time.Second)
			defer cancel()
			if err := client.Stop(stopCtx); err != nil {
				lg.Errorf("worker did not stop cleanly: %v", err)
			}
			listenerPool.Close()
			// close the idle database connections too, so the database can go to sleep
			sqlDB.SetMaxIdleConns(0)
			sqlDB.SetMaxIdleConns(c.DB.DBMaxIdleConns)
		}, nil
	}
}
