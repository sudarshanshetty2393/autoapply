package logger

import (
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
	if logger == nil {
		InitLogger()
	}

	return logger
}
