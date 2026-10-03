package loggerlib

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"
)

var (
	instance *SlogLogger
	once     sync.Once
)

type ctxKey string

// RequestIdKey is the context key the *Ctx methods read the request id from.
const RequestIdKey ctxKey = "X-REQUEST-ID"

// LevelFatal sits above slog.LevelError; Fatal logs at this level then exits.
const LevelFatal = slog.Level(12)

// callerSkip skips runtime.Callers, log and the public logger method so the
// record's source is the line that called the logger.
const callerSkip = 3

type Logger interface {
	Info(args ...interface{})
	Infof(template string, args ...interface{})
	Warn(args ...interface{})
	Warnf(template string, args ...interface{})
	Error(args ...interface{})
	Errorf(template string, args ...interface{})
	Debug(args ...interface{})
	Debugf(template string, args ...interface{})
	Fatal(args ...interface{})
	Fatalf(template string, args ...interface{})
	With(args ...interface{}) Logger
	Sync() error
}

type SlogLogger struct {
	logger *slog.Logger
}

type LoggerConfig struct {
	Level       string
	Development bool
	Encoding    string
}

func NewLogger(config LoggerConfig) *SlogLogger {
	once.Do(func() {
		opts := &slog.HandlerOptions{
			Level:       toSlogLevel(config.Level),
			AddSource:   true,
			ReplaceAttr: replaceLevelName,
		}

		var handler slog.Handler
		if strings.EqualFold(config.Encoding, "console") {
			handler = slog.NewTextHandler(os.Stdout, opts)
		} else {
			handler = slog.NewJSONHandler(os.Stdout, opts)
		}

		instance = &SlogLogger{logger: slog.New(handler)}
		slog.SetDefault(instance.logger)
	})

	return instance
}

func (l *SlogLogger) Info(args ...interface{}) {
	l.log(context.Background(), slog.LevelInfo, fmt.Sprint(args...))
}

func (l *SlogLogger) Infof(template string, args ...interface{}) {
	l.log(context.Background(), slog.LevelInfo, fmt.Sprintf(template, args...))
}

func (l *SlogLogger) Warn(args ...interface{}) {
	l.log(context.Background(), slog.LevelWarn, fmt.Sprint(args...))
}

func (l *SlogLogger) Warnf(template string, args ...interface{}) {
	l.log(context.Background(), slog.LevelWarn, fmt.Sprintf(template, args...))
}

func (l *SlogLogger) Error(args ...interface{}) {
	l.log(context.Background(), slog.LevelError, fmt.Sprint(args...))
}

func (l *SlogLogger) Errorf(template string, args ...interface{}) {
	l.log(context.Background(), slog.LevelError, fmt.Sprintf(template, args...))
}

func (l *SlogLogger) Debug(args ...interface{}) {
	l.log(context.Background(), slog.LevelDebug, fmt.Sprint(args...))
}

func (l *SlogLogger) Debugf(template string, args ...interface{}) {
	l.log(context.Background(), slog.LevelDebug, fmt.Sprintf(template, args...))
}

func (l *SlogLogger) Fatal(args ...interface{}) {
	l.log(context.Background(), LevelFatal, fmt.Sprint(args...))
	os.Exit(1)
}

func (l *SlogLogger) Fatalf(template string, args ...interface{}) {
	l.log(context.Background(), LevelFatal, fmt.Sprintf(template, args...))
	os.Exit(1)
}

func (l *SlogLogger) With(args ...interface{}) Logger {
	return &SlogLogger{logger: l.logger.With(args...)}
}

// Slog exposes the underlying logger for libraries that accept a *slog.Logger.
func (l *SlogLogger) Slog() *slog.Logger {
	return l.logger
}

func (l *SlogLogger) Sync() error {
	return nil
}

func (l *SlogLogger) InfoCtx(ctx context.Context, msg string, args ...interface{}) {
	l.withRequestId(ctx).log(ctx, slog.LevelInfo, fmt.Sprintf(msg, args...))
}

func (l *SlogLogger) WarnCtx(ctx context.Context, msg string, args ...interface{}) {
	l.withRequestId(ctx).log(ctx, slog.LevelWarn, fmt.Sprintf(msg, args...))
}

func (l *SlogLogger) ErrorCtx(ctx context.Context, msg string, args ...interface{}) {
	l.withRequestId(ctx).log(ctx, slog.LevelError, fmt.Sprintf(msg, args...))
}

func (l *SlogLogger) DebugCtx(ctx context.Context, msg string, args ...interface{}) {
	l.withRequestId(ctx).log(ctx, slog.LevelDebug, fmt.Sprintf(msg, args...))
}

func (l *SlogLogger) withRequestId(ctx context.Context) *SlogLogger {
	requestId := ctx.Value(RequestIdKey)
	if requestId != nil {
		return &SlogLogger{logger: l.logger.With("requestId", requestId)}
	}

	return l
}

// log writes one record with the caller of the public method as its source.
func (l *SlogLogger) log(ctx context.Context, level slog.Level, msg string) {
	if !l.logger.Enabled(ctx, level) {
		return
	}

	var pcs [1]uintptr

	runtime.Callers(callerSkip, pcs[:])

	record := slog.NewRecord(time.Now(), level, msg, pcs[0])
	_ = l.logger.Handler().Handle(ctx, record)
}

func toSlogLevel(level string) slog.Level {
	switch strings.ToLower(level) {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	case "fatal":
		return LevelFatal
	default:
		return slog.LevelInfo
	}
}

func replaceLevelName(_ []string, attr slog.Attr) slog.Attr {
	if attr.Key == slog.LevelKey {
		if level, ok := attr.Value.Any().(slog.Level); ok && level == LevelFatal {
			attr.Value = slog.StringValue("FATAL")
		}
	}

	return attr
}
