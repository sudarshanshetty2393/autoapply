package worker

import (
	"context"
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

	// pgx pool only for LISTEN/NOTIFY, so new jobs start without waiting for a poll
	listenerConfig, err := pgxpool.ParseConfig(storage.BuildDSN(c.DB))
	if err != nil {
		lg.Errorf("failed to parse listener config: %v", err)
		return
	}
	listenerConfig.MaxConns = int32(c.Worker.PgxMaxConns) //nolint:gosec // small configured value

	listenerPool, err := pgxpool.NewWithConfig(context.Background(), listenerConfig)
	if err != nil {
		lg.Errorf("failed to connect listener pool: %v", err)
		return
	}
	defer listenerPool.Close()

	infraServices, err := internal.NewInfraServices(c, db)
	if err != nil {
		lg.Errorf("failed to set up infra services: %v", err)
		return
	}

	services := internal.NewServices(repository.NewRepository(db), infraServices)
	defer infraServices.BrowserPool.Close()

	workers := river.NewWorkers()
	LoadWorkers(workers, services)

	client, err := river.NewClient(riverdatabasesql.NewWithPgxListener(sqlDB, listenerPool), &river.Config{
		Queues: map[string]river.QueueConfig{
			river.QueueDefault: {MaxWorkers: c.Worker.MaxWorkers},
			queue.QueueLLM:     {MaxWorkers: c.LLM.Workers},
			queue.QueueUser:    {MaxWorkers: c.Worker.UserWorkers},
			queue.QueueApply:   {MaxWorkers: c.Browser.MaxPages},
		},
		Workers:                     workers,
		PeriodicJobs:                LoadPeriodicJobs(c),
		FetchPollInterval:           time.Duration(c.Worker.FetchPollSeconds) * time.Second,
		JobTimeout:                  time.Duration(c.Worker.JobTimeoutSeconds) * time.Second,
		CompletedJobRetentionPeriod: time.Duration(c.Worker.CompletedJobsKeepHr) * time.Hour,
		Logger:                      logger.GetSlog(),
		ErrorHandler:                errorHandler{},
	})
	if err != nil {
		lg.Errorf("failed to create job worker: %v", err)
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := client.Start(ctx); err != nil {
		lg.Errorf("failed to start job worker: %v", err)
		return
	}

	lg.Infof("worker started: %d workers, polling every %ds", c.Worker.MaxWorkers, c.Worker.FetchPollSeconds)

	go PollTelegram(ctx, infraServices.TelegramClient, services.NotificationService)

	<-ctx.Done()

	lg.Infof("stopping worker, waiting up to %ds for running jobs", c.Worker.ShutdownSeconds)

	stopCtx, cancel := context.WithTimeout(context.Background(), time.Duration(c.Worker.ShutdownSeconds)*time.Second)
	defer cancel()

	if err := client.Stop(stopCtx); err != nil {
		lg.Errorf("worker did not stop cleanly: %v", err)
		return
	}

	lg.Infof("worker stopped")
}
