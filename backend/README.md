# AutoApply backend

Go service for AutoApply, structured like the cognito service: see [CLAUDE.md](CLAUDE.md) for layers
and patterns, and [`docs/requirements.md`](../docs/requirements.md) for the product requirements.

## Run locally (no Docker)

Requirements: Go (see `go.mod`) and a local PostgreSQL 16 (`brew services start postgresql@16`).

```sh
cd backend
make tools              # air, swag, golangci-lint into $(go env GOPATH)/bin
cp .env.example .env    # pick the database in DB_DBNAME (autoapply_test or autoapply)
make dev                # create DB if missing, migrate, run with hot reload
curl localhost:8080/health
```

Swagger UI: http://localhost:8080/swagger/index.html

## Logging in (local)

1. In `.env`: `AUTH_BOOTSTRAPADMINEMAIL=<your gmail>`, `AUTH_DEVLOGIN=true`, `CRYPTO_KEYS=1:<key>`
   (key from `go run cmd/main.go crypto genkey`).
2. With Google credentials set: open http://localhost:8080/api/v1/auth/login in a browser.
   Without them (local only):
   ```sh
   curl -c jar -X POST localhost:8080/api/v1/auth/dev-login -H 'Content-Type: application/json' \
        -d '{"email":"<your gmail>"}'
   curl -b jar localhost:8080/api/v1/auth/me
   ```
3. Invite others as admin: `curl -b jar -X POST localhost:8080/api/v1/admin/invites -H 'Content-Type: application/json' -d '{"email":"friend@gmail.com","role":"USER"}'`

## Commands

`cmd/main.go` takes one command:

| Command | What it does |
|---|---|
| `appserver` | Runs migrations, then the HTTP API |
| `worker` | Background jobs: resume text, crawling, matching, applying (dry run), alerts, cleanup |
| `migrate` | Applies pending gormigrate migrations |
| `rollback [id]` | Rolls back the last migration, or back to migration `id` |
| `seed companies\|salary-bands [file]` | Loads the company directory or salary bands from `seed/` |
| `crypto genkey` | Prints a new AES-256 key for `CRYPTO_KEYS` |

## Tests

```sh
make test                                     # unit tests
TEST_INTEGRATION=1 go test ./...              # + database tests on the DB in .env (each test rolls back)
TEST_INTEGRATION=1 TEST_DB=container go test ./...   # same, on a throwaway Postgres (needs Docker)
TEST_BROWSER=1 go test ./internal/application/apply -run TestLiveDryRun -v   # fill real forms, never submit
```

## Docker (for deploying)

```sh
docker build -t autoapply .                        # from the repo root
docker run --env-file backend/.env -p 8080:8080 autoapply appserver
docker run --env-file backend/.env autoapply worker
```

The image has Chromium (form filling) and poppler (`pdftotext`); set `ENV=prod` and the real settings.

## Adding a table

1. `make generate-migration name=create_users` creates `migrations/<timestamp>_create_users.go`.
2. In it, define a snapshot struct of the table and call `tx.AutoMigrate(&User{})` (rollback: `tx.Migrator().DropTable`).
3. Add `Migration<timestamp>_create_users()` to `getMigrations()` in `migrations/migration.go`.
4. Add `internal/entity/user.go` (embeds `BaseModel`) and `internal/infrastructure/repository/user.go`,
   then register the repository in `repository.go`.
