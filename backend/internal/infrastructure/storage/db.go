package storage

import (
	"log/slog"
	"strings"
	"sync"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/config"
)

// Assumption: This function is used to connect to a Postgres database
// Atmost one connection is created.
// Singleton pattern is used to create connection here.
var (
	db   *gorm.DB
	once sync.Once
)

func ConnectPostgresDB(dbCfg config.DBConfig) *gorm.DB {
	var err error

	once.Do(func() {
		db, err = gorm.Open(postgres.Open(BuildDSN(dbCfg)), &gorm.Config{Logger: newGormLogger(dbCfg)})
		if err != nil {
			panic(err)
		}

		// Set connection pool settings
		sqlDB, err := db.DB()
		if err != nil {
			panic(err)
		}

		// Set the maximum number of open connections
		sqlDB.SetMaxOpenConns(dbCfg.DBMaxOpenConns)

		// Set the maximum number of idle connections
		sqlDB.SetMaxIdleConns(dbCfg.DBMaxIdleConns)

		// Set the maximum lifetime of a connection
		sqlDB.SetConnMaxLifetime(time.Duration(dbCfg.DBMaxConnMinute) * time.Minute)
		sqlDB.SetConnMaxIdleTime(time.Duration(dbCfg.DBMaxIdleSeconds) * time.Second)

		if err = sqlDB.Ping(); err != nil {
			panic(err)
		}
	})

	return db
}

func GetDB() *gorm.DB {
	return db
}

// BuildDSN builds a keyword/value connection string. User and password are
// left out when empty so a local Postgres falls back to the OS user.
func BuildDSN(dbCfg config.DBConfig) string {
	parts := []string{
		"host=" + dbCfg.DBHost,
		"port=" + dbCfg.DBPort,
		"dbname=" + dbCfg.DBName,
		"sslmode=" + dbCfg.DBSSLMode,
	}

	if dbCfg.DBUser != "" {
		parts = append(parts, "user="+dbCfg.DBUser)
	}

	if dbCfg.DBPassword != "" {
		parts = append(parts, "password="+dbCfg.DBPassword)
	}

	return strings.Join(parts, " ")
}

// CloseDB closes the underlying connection pool; call it once on shutdown.
func CloseDB() {
	if db == nil {
		return
	}

	if sqlDB, err := db.DB(); err == nil {
		_ = sqlDB.Close()
	}
}

// newGormLogger logs slow queries and real errors through slog; "record not found"
// is a normal answer for us and is never logged.
func newGormLogger(dbCfg config.DBConfig) gormlogger.Interface {
	level := map[string]gormlogger.LogLevel{
		"silent": gormlogger.Silent,
		"error":  gormlogger.Error,
		"warn":   gormlogger.Warn,
		"info":   gormlogger.Info,
	}[strings.ToLower(dbCfg.DBLogLevel)]
	if level == 0 {
		level = gormlogger.Warn
	}

	return gormlogger.NewSlogLogger(slog.Default(), gormlogger.Config{
		SlowThreshold:             time.Duration(dbCfg.DBSlowQueryMs) * time.Millisecond,
		LogLevel:                  level,
		IgnoreRecordNotFoundError: true,
		ParameterizedQueries:      true,
	})
}
