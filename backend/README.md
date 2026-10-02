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

## Commands

`cmd/main.go` takes one command:

| Command | What it does |
|---|---|
| `appserver` | Runs migrations, then the HTTP API |
| `migrate` | Applies pending gormigrate migrations |
| `rollback [id]` | Rolls back the last migration, or back to migration `id` |

## Adding a table

1. `make generate-migration name=create_users` creates `migrations/<timestamp>_create_users.go`.
2. In it, define a snapshot struct of the table and call `tx.AutoMigrate(&User{})` (rollback: `tx.Migrator().DropTable`).
3. Add `Migration<timestamp>_create_users()` to `getMigrations()` in `migrations/migration.go`.
4. Add `internal/entity/user.go` (embeds `BaseModel`) and `internal/infrastructure/repository/user.go`,
   then register the repository in `repository.go`.
