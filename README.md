# pt_backend

Go HTTP API backed by Postgres (pgx). Migrations are managed with goose.

## Requirements

- Go 1.26+
- PostgreSQL
- goose CLI:
  ```sh
  go install github.com/pressly/goose/v3/cmd/goose@latest
  ```

## Configuration

The server reads these environment variables. It does **not** load `.env`.
Set them in your shell or run configuration.

| Variable       | Required | Default       | Notes                                                  |
| -------------- | -------- | ------------- | ------------------------------------------------------ |
| `DATABASE_URL` | yes      |               | e.g. `postgres://user:password@localhost:5432/pt?sslmode=disable` |
| `PORT`         | no       | `8080`        |                                                        |
| `APP_ENV`      | no       | `development` | `production` switches logs to JSON                     |
| `LOG_LEVEL`    | no       | `debug`       | `debug`, `info`, `success`, `warn`, `error`            |

goose reads its own settings from `.env`. Copy the example and fill in your
database URL:

```sh
cp .env.example .env
```

## Running locally

1. Create the database (e.g. `createdb pt`).
2. Apply migrations: `goose up`
3. Start the server:
   ```powershell
   # PowerShell
   $env:DATABASE_URL = "postgres://user:password@localhost:5432/pt?sslmode=disable"
   go run .
   ```
   ```sh
   # bash
   DATABASE_URL="postgres://user:password@localhost:5432/pt?sslmode=disable" go run .
   ```
4. Check it: `curl http://localhost:8080/health`

## Migrations

Migration files live in `db/migrations/`. Run every goose command from the repo
root so it picks up `.env`. The app never runs migrations on startup.

Create a migration (`-s` gives sequential numbers such as `00002_...`):

```sh
goose create -s add_food_nutrients sql
```

Fill in both sections. Every migration must have a working Down:

```sql
-- +goose Up
ALTER TABLE foods ADD COLUMN calories INTEGER;

-- +goose Down
ALTER TABLE foods DROP COLUMN calories;
```

Common commands:

| Command        | What it does                          |
| -------------- | ------------------------------------- |
| `goose status` | List applied and pending migrations   |
| `goose up`     | Apply all pending migrations          |
| `goose down`   | Roll back the most recent migration   |
| `goose redo`   | Roll back and re-apply the latest one |

Run `goose redo` before you commit a new migration to test its Down section.

## API

| Method | Path               | Description                   |
| ------ | ------------------ | ----------------------------- |
| GET    | `/health`          | Liveness plus a database ping |
| POST   | `/food/foods`      | Create a food                 |
| GET    | `/food/foods`      | List foods                    |
| GET    | `/food/foods/{id}` | Get a food by id              |

## Project layout

```
main.go, main_router.go   entrypoint and top-level route mounting
core/                     config, logger, httpx (JSON helpers, middleware)
db/                       app-wide pool (db.Main) and migrations/
features/<feature>/       one folder per feature:
  models/<feature>_model.go entities and request types
  <feature>_repository.go   all SQL
  <feature>_service.go      business logic (no DB code)
  <feature>_controller.go   HTTP handlers
  <feature>_router.go       routes for the feature
```

Coding conventions are in
[`.claude/skills/go-coding-standards/SKILL.md`](.claude/skills/go-coding-standards/SKILL.md).

## Before committing

```sh
gofmt -l .
go build ./...
go vet ./...
```
