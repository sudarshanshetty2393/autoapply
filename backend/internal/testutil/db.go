// Package testutil gives integration tests a real Postgres connection.
//
// Each test gets its own transaction, rolled back when the test ends, so tests
// never leave rows behind and can run against a shared test database. Enabled
// with TEST_INTEGRATION=1 (DB_* settings come from the environment or backend/.env).
// With TEST_DB=container a throwaway Postgres is started with testcontainers-go instead.
package testutil

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/common"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/config"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/entity"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/roleenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/userstatusenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/storage"
)

var (
	db      *gorm.DB
	dbErr   error
	dbOnce  sync.Once
	envOnce sync.Once
)

// TxDB returns a transaction for this test, or skips when integration tests are off.
func TxDB(t *testing.T) *gorm.DB {
	t.Helper()

	if os.Getenv("TEST_INTEGRATION") != "1" {
		t.Skip("set TEST_INTEGRATION=1 to run database tests")
	}

	dbOnce.Do(func() {
		loadEnv()

		if useContainer() {
			if dbErr = startContainer(); dbErr != nil {
				return
			}
		}

		cfg, err := config.LoadConfig(&config.Config{})
		if err != nil {
			dbErr = err
			return
		}

		db, dbErr = gorm.Open(postgres.Open(storage.BuildDSN(cfg.DB)), &gorm.Config{Logger: logger.Discard})
	})

	if dbErr != nil {
		t.Fatalf("connecting to test database: %v", dbErr)
	}

	// one transaction is one connection: lookups that normally run side by side must take turns
	common.RunSequentially.Store(true)

	tx := db.Begin()
	if tx.Error != nil {
		t.Fatalf("begin: %v", tx.Error)
	}

	t.Cleanup(func() { tx.Rollback() })

	return tx
}

// BaseDB returns the shared (non-transaction) connection, for building clients
// such as the job queue; tests must still write through TxDB.
func BaseDB(t *testing.T) *gorm.DB {
	t.Helper()
	TxDB(t)

	return db
}

// CreateUser inserts an active user inside the test transaction.
func CreateUser(t *testing.T, tx *gorm.DB, email string) entity.User {
	t.Helper()

	user := entity.User{Email: email, Role: roleenum.USER, Status: userstatusenum.ACTIVE}
	if err := tx.Create(&user).Error; err != nil {
		t.Fatalf("creating user: %v", err)
	}

	return user
}

// loadEnv loads backend/.env (if present) without overriding real env vars.
func loadEnv() {
	envOnce.Do(func() {
		dir, _ := os.Getwd()
		for i := 0; i < 6; i++ {
			candidate := filepath.Join(dir, ".env")
			if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
				candidate = filepath.Join(dir, "backend", ".env")
			}
			if _, err := os.Stat(candidate); err == nil {
				_ = godotenv.Load(candidate)
				return
			}
			dir = filepath.Dir(dir)
		}
	})
}
