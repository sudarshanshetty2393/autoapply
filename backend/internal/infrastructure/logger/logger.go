package logger

import (
	"log/slog"
	"sync"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/config"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/loggerlib"
)

var (
	logger *loggerlib.SlogLogger
	once   sync.Once
)

func InitLogger() {
	once.Do(func() {
		cfg := loggerlib.LoggerConfig{
			Level:       "debug",
			Development: false,
			Encoding:    "json",
		}

		if c, err := config.NewConfig(); err == nil {
			cfg.Level = c.Log.Level
			cfg.Encoding = c.Log.Encoding
			cfg.Development = c.IsLocal()
		}

		logger = loggerlib.NewLogger(cfg)
	})
}

func GetLogger() *loggerlib.SlogLogger {
	InitLogger() // does nothing after the first time, and is safe from several goroutines

	return logger
}

// GetSlog returns the underlying *slog.Logger for libraries that take one (River).
func GetSlog() *slog.Logger {
	return GetLogger().Slog()
}
