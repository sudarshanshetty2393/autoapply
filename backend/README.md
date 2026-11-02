# VighnaX backend

Go service for VighnaX (repo and module still named autoapply), structured like the cognito service: see [CLAUDE.md](CLAUDE.md) for layers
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

Sign-in is Google only, locally too.

1. In `.env`: `GOOGLE_CLIENTID`, `GOOGLE_CLIENTSECRET` (an OAuth client whose redirect URI is
   `GOOGLE_REDIRECTURL`), `AUTH_ADMINEMAILS=<your gmail>`, `CRYPTO_KEYS=1:<key>`
   (key from `go run cmd/main.go crypto genkey`).
2. Open the web app and choose "Continue with Google". An email in `AUTH_ADMINEMAILS` always signs in as
   ADMIN; anyone else needs an invite (Admin page).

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

Production runs `compose.yaml` at the repo root (Caddy with HTTPS and the web app, the appserver and the worker);
see [`docs/deploy.md`](../docs/deploy.md). The backend image alone:

```sh
docker build -t vighnax-app .                      # from the repo root
docker run --env-file backend/.env -p 8080:8080 vighnax-app appserver
docker run --env-file backend/.env vighnax-app worker
```

The image has Chromium (form filling) and poppler (`pdftotext`); set `ENV=prod` and the real settings.

## Adding a table

1. `make generate-migration name=create_users` creates `migrations/<timestamp>_create_users.go`.
2. In it, define a snapshot struct of the table and call `tx.AutoMigrate(&User{})` (rollback: `tx.Migrator().DropTable`).
3. Add `Migration<timestamp>_create_users()` to `getMigrations()` in `migrations/migration.go`.
4. Add `internal/entity/user.go` (embeds `BaseModel`) and `internal/infrastructure/repository/user.go`,
   then register the repository in `repository.go`.
