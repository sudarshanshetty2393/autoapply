package appserver

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	sentrygin "github.com/getsentry/sentry-go/gin"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"

	"github.com/sudarshanshetty2393/autoapply/backend/internal"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/common"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/config"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/errorreport"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/repository"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/storage"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/customvalidator"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/handlers"
)

const readHeaderTimeout = 10 * time.Second

func StartServer() {
	// Load configuration
	c, err := config.NewConfig()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// Initiate logger
	logger.InitLogger()

	flushErrors := errorreport.Init(c, "appserver")
	defer flushErrors()

	if !c.IsLocal() {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()
	r.Use(RequestIdMiddleware(), sentrygin.New(sentrygin.Options{Repanic: true}), RateLimitByIP(c.RateLimit))
	validatorEngine := customvalidator.NewCustomValidator()
	binding.Validator = validatorEngine

	// Behind Caddy the client IP comes from X-Forwarded-For, trusted only from SERVERTRUSTEDPROXIES;
	// with none set the TCP peer address is the client IP.
	if err := r.SetTrustedProxies(common.SplitList(c.ServerTrustedProxies)); err != nil {
		logger.GetLogger().Errorf("failed to set trusted proxies: %v", err)
		return
	}

	// Connect to the database using the configuration
	db := storage.ConnectPostgresDB(c.DB)
	defer storage.CloseDB()

	// Clients, keys, queue and settings; fails fast on bad config
	infraServices, err := internal.NewInfraServices(c, db)
	if err != nil {
		logger.GetLogger().Errorf("failed to set up infra services: %v", err)
		return
	}

	repository := repository.NewRepository(db)
	services := internal.NewServices(repository, infraServices)
	LoadRoutes(r, services)

	if c.GoogleIssuerURL() != config.GoogleIssuer {
		logger.GetLogger().Warnf("google sign-in uses a stand-in at %s (ENV=local only)", c.GoogleIssuerURL())
	}

	serverAddress := fmt.Sprintf("%s:%s", c.ServerAddress, c.ServerPort)
	srv := &http.Server{
		Addr:              serverAddress,
		Handler:           r,
		ReadHeaderTimeout: readHeaderTimeout,
	}

	go func() {
		defer handlers.PanicHandler()

		logger.GetLogger().Infof("starting http server on %s", serverAddress)

		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.GetLogger().Errorf("failed to run HTTP server: %v", err)
			stopProcess()
		}
	}()

	waitForShutdown(srv, c.ServerShutdownTimeout)
}

// waitForShutdown blocks until SIGINT/SIGTERM, then lets in-flight requests finish.
func waitForShutdown(srv *http.Server, timeoutSeconds int) {
	log := logger.GetLogger()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Infof("shutting down http server, waiting up to %ds for in-flight requests", timeoutSeconds)

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutSeconds)*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Errorf("graceful shutdown failed: %v", err)
		return
	}

	log.Infof("http server stopped")
}

// stopProcess sends SIGTERM to this process so waitForShutdown returns and deferred cleanup runs.
func stopProcess() {
	if p, err := os.FindProcess(os.Getpid()); err == nil {
		_ = p.Signal(syscall.SIGTERM)
	}
}
