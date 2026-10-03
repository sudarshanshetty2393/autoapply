package testutil

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	gormpg "gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/sudarshanshetty2393/autoapply/backend/migrations"
)

const (
	containerImage   = "pgvector/pgvector:pg16"
	containerName    = "autoapply-test-postgres"
	containerDB      = "autoapply_test"
	containerUser    = "autoapply"
	containerPass    = "autoapply"
	containerTimeout = 2 * time.Minute
	migrateLockKey   = 7468201
)

// useContainer is true with TEST_DB=container: tests then run on a throwaway Postgres
// (with pgvector) started by testcontainers-go instead of the database in .env.
func useContainer() bool {
	return os.Getenv("TEST_DB") == "container"
}

// startContainer starts (or reuses, across test packages) the test Postgres, points the
// DB_* settings at it and runs the migrations once.
func startContainer() error {
	ctx, cancel := context.WithTimeout(context.Background(), containerTimeout)
	defer cancel()

	pg, err := postgres.Run(ctx, containerImage,
		postgres.WithDatabase(containerDB),
		postgres.WithUsername(containerUser),
		postgres.WithPassword(containerPass),
		postgres.BasicWaitStrategies(),
		testcontainers.CustomizeRequest(testcontainers.GenericContainerRequest{
			ContainerRequest: testcontainers.ContainerRequest{Name: containerName},
			Reuse:            true,
		}),
	)
	if err != nil {
		return fmt.Errorf("starting test postgres: %w", err)
	}

	host, err := pg.Host(ctx)
	if err != nil {
		return err
	}

	port, err := pg.MappedPort(ctx, "5432/tcp")
	if err != nil {
		return err
	}

	for k, v := range map[string]string{
		"DB_DBHOST": host, "DB_DBPORT": port.Port(), "DB_DBNAME": containerDB,
		"DB_DBUSER": containerUser, "DB_DBPASSWORD": containerPass, "DB_DBSSLMODE": "disable",
	} {
		if err := os.Setenv(k, v); err != nil {
			return err
		}
	}

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port.Port(), containerUser, containerPass, containerDB)

	db, err := gorm.Open(gormpg.Open(dsn), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		return err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer func() { _ = sqlDB.Close() }()

	// test packages run in parallel processes; one migrates while the others wait
	conn, err := sqlDB.Conn(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()

	if _, err := conn.ExecContext(ctx, "SELECT pg_advisory_lock($1)", migrateLockKey); err != nil {
		return err
	}
	defer func() { _, _ = conn.ExecContext(context.Background(), "SELECT pg_advisory_unlock($1)", migrateLockKey) }()

	return migrations.Run(db)
}
