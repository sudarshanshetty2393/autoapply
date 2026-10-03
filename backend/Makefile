# This Makefile contains various targets for building, running, and managing the AutoApply backend.
# Run every target from the backend/ directory.

# DB settings (DB_DBNAME, ...) come from .env when present, the same values the app reads.
-include .env

GOBIN        := $(shell go env GOPATH)/bin
DB_DBHOST    ?= localhost
DB_DBPORT    ?= 5432
DB_DBNAME    ?= autoapply
DB_DBSSLMODE ?= disable

# libpq settings for psql, built from the same DB_* values the app uses.
# User and password are only set when present, so local Postgres can use the OS user.
PG_ENV := PGHOST=$(DB_DBHOST) PGPORT=$(DB_DBPORT) PGSSLMODE=$(DB_DBSSLMODE) PGCONNECT_TIMEOUT=10 \
	$(if $(DB_DBUSER),PGUSER='$(DB_DBUSER)') $(if $(DB_DBPASSWORD),PGPASSWORD='$(DB_DBPASSWORD)')

# Target: run
# Description: Runs the Go application using the main.go file in the cmd directory (migrates, then serves).
run:
	go run cmd/main.go appserver

# Target: worker
# Description: Runs the background job worker (resume text extraction, crawling, matching, applying).
worker:
	go run cmd/main.go worker

# Target: dev
# Description: Creates the database if needed, then runs the appserver with hot reload (Air).
dev: db-create
	$(GOBIN)/air

# Target: migrate
# Description: Runs the Go application to perform database migrations.
migrate:
	go run cmd/main.go migrate

# Target: rollback
# Description: Runs the Go application to rollback database migrations.
# Parameters:
#   - version: Optional. Migration ID to roll back to (e.g. 20261002000001_init); without it only the last migration is rolled back.
rollback:
	go run cmd/main.go rollback $(version)

# Target: generate-migration
# Description: Runs the migration.sh script with the specified migration name.
# Parameters:
#   - name: The name of the migration to generate.
generate-migration:
	./migration.sh $(name)

# Target: db-check
# Description: Connects with the DB_* values from .env and prints the server, user and database.
db-check:
	@$(PG_ENV) psql -d $(DB_DBNAME) -tAc \
		"SELECT 'connected: ' || current_user || '@' || inet_server_addr() || ' db=' || current_database() || ' | ' || version()"

# Target: db-create
# Description: Creates the database named by DB_DBNAME on the DB_DBHOST server if it does not exist.
# The DB user needs CREATEDB permission; otherwise create the database once as an admin.
db-create:
	@$(PG_ENV) psql -d postgres -tAc "SELECT 1 FROM pg_database WHERE datname='$(DB_DBNAME)'" | grep -q 1 \
		|| $(PG_ENV) createdb $(DB_DBNAME)

# Target: seed-companies
# Description: Loads the company directory from seed/companies.csv (safe to run again).
seed-companies:
	go run cmd/main.go seed companies

# Target: seed-salary-bands
# Description: Loads estimated CTC bands from seed/salary_bands.csv for companies in the directory.
seed-salary-bands:
	go run cmd/main.go seed salary-bands

# Target: app-build
# Description: Builds the Go application into an executable named "autoapply" in bin/.
app-build:
	go build -o bin/autoapply cmd/main.go

# Target: test
# Description: Runs all unit tests with the race detector.
test:
	go test -race -count=1 ./...

# Target: lint
# Description: Runs the golangci-lint tool to perform static code analysis on the Go code.
lint:
	$(GOBIN)/golangci-lint run ./...

# Target: fmt
# Description: Formats the Go code with the formatters configured in .golangci.yaml.
fmt:
	$(GOBIN)/golangci-lint fmt ./...

# Target: swagger
# Description: Generates swagger documentation from code annotations.
swagger:
	$(GOBIN)/swag init -g cmd/main.go -o docs --parseInternal --requiredByDefault

# Target: tools
# Description: Installs the Go developer tools used by this Makefile.
tools:
	go install github.com/air-verse/air@latest
	go install github.com/swaggo/swag/cmd/swag@v1.16.6
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest

.PHONY: run worker dev migrate rollback generate-migration db-check db-create seed-companies seed-salary-bands app-build test lint fmt swagger tools
