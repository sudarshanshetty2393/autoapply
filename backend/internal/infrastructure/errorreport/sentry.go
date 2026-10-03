// Package errorreport sends errors and panics to Sentry when SENTRY_DSN is set.
package errorreport

import (
	"context"
	"errors"
	"time"

	"github.com/getsentry/sentry-go"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/config"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/loggerlib"
)

var enabled bool

// Init starts the Sentry client; it returns a flush function to call before the process exits.
func Init(c *config.Config, serverName string) func() {
	if c.Sentry.DSN == "" {
		return func() {}
	}

	environment := c.Sentry.Environment
	if environment == "" {
		environment = string(c.Env)
	}

	err := sentry.Init(sentry.ClientOptions{
		Dsn:              c.Sentry.DSN,
		Environment:      environment,
		ServerName:       serverName,
		EnableTracing:    c.Sentry.TracesSampleRate > 0,
		TracesSampleRate: c.Sentry.TracesSampleRate,
		AttachStacktrace: true,
	})
	if err != nil {
		logger.GetLogger().Errorf("sentry disabled: %v", err)
		return func() {}
	}

	enabled = true
	logger.GetLogger().Infof("sentry error reporting on (%s)", environment)

	return func() { sentry.Flush(time.Duration(c.Sentry.FlushSeconds) * time.Second) }
}

// Capture reports an error with the request id (when there is one) and extra tags.
func Capture(ctx context.Context, err error, tags map[string]string) {
	if !enabled || err == nil {
		return
	}

	hub := sentry.GetHubFromContext(ctx)
	if hub == nil {
		hub = sentry.CurrentHub().Clone()
	}

	hub.WithScope(func(scope *sentry.Scope) {
		if requestId, ok := ctx.Value(loggerlib.RequestIdKey).(string); ok {
			scope.SetTag("request_id", requestId)
		}
		for k, v := range tags {
			scope.SetTag(k, v)
		}
		hub.CaptureException(err)
	})
}

// CaptureMessage reports a plain error message.
func CaptureMessage(ctx context.Context, message string, tags map[string]string) {
	Capture(ctx, errors.New(message), tags)
}
