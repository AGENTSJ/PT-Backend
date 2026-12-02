# pt_backend

Go HTTP API backed by SQL Server (`database/sql` with
[go-mssqldb](https://github.com/microsoft/go-mssqldb)). Migrations are managed
with goose.

## Requirements

- Go 1.26+
- SQL Server 2016+ (2022 in Docker), or Docker to run it
- goose CLI:
  ```sh
  go install github.com/pressly/goose/v3/cmd/goose@latest
  ```

## Configuration

The server reads these environment variables. On startup it also loads `.env`
from the working directory if the file exists. Variables already set in the
environment take priority over `.env`, so production can set them directly.

| Variable       | Required | Default       | Notes                                                  |
| -------------- | -------- | ------------- | ------------------------------------------------------ |
| `DATABASE_URL` | yes      |               | e.g. `sqlserver://user:password@localhost:1433?database=pt` |
| `PORT`         | no       | `8080`        |                                                        |
| `APP_ENV`      | no       | `development` | `production` switches logs to JSON                     |
| `LOG_LEVEL`    | no       | `debug`       | `debug`, `info`, `success`, `warn`, `error`            |
| `AUTH0_DOMAIN` | yes      |               | Auth0 tenant, e.g. `dev-xxxx.us.auth0.com`             |
| `AUTH0_AUDIENCE` | yes    |               | The Auth0 API identifier, e.g. `https://api.performancetracker.app` |

### Auth

Requests carry `Authorization: Bearer <Auth0 access token>`. The token must be
RS256, signed by the tenant (keys from `https://<domain>/.well-known/jwks.json`,
cached and refreshed), with issuer `https://<domain>/`, the audience above, and
not expired. The caller is the user whose `auth_id` is the token's `sub`.

goose reads its `GOOSE_*` settings from the same `.env`. Copy the example and
fill in your database URL (both `DATABASE_URL` and `GOOSE_DBSTRING`):

```sh
cp .env.example .env
```

## Running locally

1. Start SQL Server and create the database: `docker compose up -d db-init`.
   This starts the `db` container (port `MSSQL_PORT`, default 1433) and
   creates `MSSQL_DB`. Against your own SQL Server instead, run
   `CREATE DATABASE pt` with its default case-insensitive collation.
2. Apply migrations: `go run . migrate` (or `goose up`)
3. Start the server from the repo root: `go run .`
4. Check it: `curl http://localhost:8080/health`

## Migrations

Migration files live in `db/migrations/`. Run every goose command from the repo
root so it picks up `.env`. The server never runs migrations on startup.

The binary can also run them itself, from migrations compiled into it, using
`DATABASE_URL`. This is how to migrate from the Docker image, which has no goose
CLI or `.sql` files:

```sh
go run . migrate                 # goose up
go run . migrate status          # any goose command and its arguments
docker run --rm -e DATABASE_URL=... <image> migrate
```

With no arguments the binary starts the server as before. Migrate mode doesn't
need the Auth0 settings.

Create a migration (`-s` gives sequential numbers such as `00002_...`):

```sh
goose create -s add_food_nutrients sql
```

Fill in both sections. Every migration must have a working Down:

```sql
-- +goose Up
ALTER TABLE foods ADD calories INT;

-- +goose Down
ALTER TABLE foods DROP COLUMN calories;
```

Migrations are T-SQL. Name any DEFAULT or CHECK constraint on a column you
add (`CONSTRAINT df_foods_calories DEFAULT 0`), because SQL Server won't drop
the column until Down drops the constraint by name. The conventions for types,
text lengths and timestamps are at the top of `00001_init.sql`.

Common commands:

| Command        | What it does                          |
| -------------- | ------------------------------------- |
| `goose status` | List applied and pending migrations   |
| `goose up`     | Apply all pending migrations          |
| `goose down`   | Roll back the most recent migration   |
| `goose redo`   | Roll back and re-apply the latest one |

Run `goose redo` before you commit a new migration to test its Down section.

## API

`/nutrition`, `/user-physical-profile`, `/journey-and-goals`, `/workouts`, `/sets`,
`/fatigue`, `/routines`, `/sessions`, `/advices`, `/activity` and `/user/me` routes are behind `user.Authenticate`, which puts the caller's
`auth.AuthUser` (id, authId, name, email, role) in the request context;
controllers read it with `auth.UserFromRequest(r)` (see Auth above). A
missing or invalid token is `401 UNAUTHORIZED`, and a valid token whose `sub`
has no user yet is `403 USER_NOT_REGISTERED`: the client then shows profile
completion and calls `POST /user/me`. Dates are `yyyy-MM-dd`. `{mealCode}` is
one of `BreakFast`, `MorningSnacks`, `Lunch`, `EveningSnacks`, `Dinner`.

Paginated endpoints (marked *paged* below) take `?page=` (from 1, default 1)
and `?limit=` (1 to 1000, default 30). Their `data` is
`{"items": [...], "meta": {"page", "limit", "totalPages", "totalRecords"}}`.
In code: the endpoint's request struct embeds `core.PageRequest`, the
controller fills it with `httpx.DecodeQuery` and checks it with
`validate.Struct`, and the service returns `core.NewPaginatedResponse(...)`.

| Method | Path                                                       | Description                                                            |
| ------ | ---------------------------------------------------------- | ---------------------------------------------------------------------- |
| GET    | `/health`                                                  | Liveness plus a database ping                                          |
| POST   | `/user/me`                                                 | Register the token's login as a user, `{name, email, gender, dateOfBirth}`; `authId` is the token's `sub`. Needs a valid token, not a registered user. 409 if already registered or the email is taken |
| GET    | `/user/me`                                                 | The signed-in user (authenticated)                                     |
| PUT    | `/user/me`                                                 | Update the signed-in user's `{name, gender, dateOfBirth}` (authenticated) |
| POST   | `/nutrition/foods`                                         | Add a food (servings, macros and micros per 100 g) to the catalog      |
| GET    | `/nutrition/foods?search=`                                 | Active foods by name, or searched by name, best match first; `myFoodsOnly=true` (optional) lists only the user's own foods; *paged* |
| GET    | `/nutrition/foods/{id}`                                    | Get a food                                                             |
| DELETE | `/nutrition/foods/{id}`                                    | Remove a food from the catalog (soft delete; logged days keep it)      |
| GET    | `/nutrition/days?from=&to=`                                | Stored days in a range (max 366 days), with meals and logged foods     |
| GET    | `/nutrition/days/{date}`                                   | One day; an unsaved empty day (`id` 0) if nothing is logged yet        |
| GET    | `/nutrition/days/{date}/meals/{mealCode}/suggestions`      | Foods eaten in this meal over the previous 5 days (with last serving and quantity), else the catalog; *paged* |
| POST   | `/nutrition/days/{date}/meals/{mealCode}/logged-foods`     | Log `{servingId, quantity}`; creates the day on first log              |
| PUT    | `/nutrition/logged-foods/{id}`                             | Change a logged food's serving and quantity                            |
| DELETE | `/nutrition/logged-foods/{id}`                             | Remove a logged food                                                   |
| POST   | `/user-physical-profile/physical-profiles`                                        | Record `{height, weight, activityLevel}`; becomes the active profile   |
| GET    | `/user-physical-profile/physical-profiles`                                        | Profile history, newest first                                          |
| GET    | `/user-physical-profile/physical-profiles/active`                                 | Current profile (`null` if none)                                       |
| GET    | `/user-physical-profile/physical-profiles/on/{date}`                              | Profile in effect on that date (`null` if none)                        |
| POST   | `/journey-and-goals/goals`                                 | Save `{calorieChangeGoal, stepGoal, targetWeight}` as the active goal; 409 while a journey is ongoing |
| GET    | `/journey-and-goals/goals`                                 | Goal history, newest first                                             |
| GET    | `/journey-and-goals/goals/active`                          | Current goal (`null` if none)                                          |
| GET    | `/journey-and-goals/goals/on/{date}`                       | Goal in effect on that date (`null` if none)                           |
| POST   | `/journey-and-goals/journeys`                              | Start a journey `{startDate}` against the active goal (one at a time)  |
| GET    | `/journey-and-goals/journeys`                              | All journeys, most recently started first, with goal and start physical profile |
| GET    | `/journey-and-goals/journeys/active`                       | The ongoing journey (`null` if none)                                   |
| POST   | `/journey-and-goals/journeys/active/log`                   | Sync `{days:[{date, steps}]}` and return the ongoing journey with fresh progress |
| POST   | `/journey-and-goals/journeys/{id}/stop`                    | End as `Failed` with `{tillDate, stoppingReason}`                      |
| POST   | `/journey-and-goals/journeys/{id}/complete`                | End as `Succeeded` with `{tillDate}`                                   |
| DELETE | `/journey-and-goals/journeys/{id}`                         | Remove an ended journey                                                |
| POST   | `/activity/steps/sync`                                     | Save `{days:[{date, steps}]}` (1–366 distinct dates); overwrites those dates |
| GET    | `/activity/steps?from=&to=`                                | Synced steps per date in a range (max 366 days), oldest first          |
| POST   | `/workouts`                                                | Add a custom workout `{name, description, imageUrl, volumes:[{muscleCode, volume}]}` |
| GET    | `/workouts?search=`                                        | Active default + custom workouts (with volumes, `activeSetCount`), or search by name |
| GET    | `/workouts/{id}`                                           | Workout with your `note` and `percentageDrop`                          |
| PUT    | `/workouts/{id}`                                           | Replace a custom workout's definition and volumes                      |
| DELETE | `/workouts/{id}`                                           | Remove a custom workout (soft delete; routines hide it, sessions keep it) |
| PUT    | `/workouts/{id}/note`                                      | Save your note `{note}`; blank removes it                               |
| PUT    | `/workouts/{id}/percentage-drop`                           | Save `{percentageDrop}` (0 to <100)                                     |
| DELETE | `/workouts/{id}/percentage-drop`                           | Back to the app default (`percentageDrop` null)                        |
| POST   | `/sets`                                                    | Add a set `{workoutId, value}` (kg); weights are unique per workout   |
| GET    | `/sets?workoutId=`                                         | Your sets of a workout, lightest first, with logs and `pr`; without `workoutId`, all your sets (by workout) |
| PUT    | `/sets/{id}`                                               | Enable or disable a set `{isActive}`                                   |
| DELETE | `/sets/{id}`                                               | Remove a set and its logs                                              |
| PUT    | `/sets/{id}/logs/{date}`                                   | Log `{value}` reps on that date (one per set per date; replaces); returns the set |
| DELETE | `/sets/{id}/logs/{date}`                                   | Undo that date's log; returns the set                                  |
| POST   | `/routines`                                                | Create `{name, description, workoutIds}` at the end of your routines   |
| GET    | `/routines`                                                | Your routines in order, with workouts                                  |
| PUT    | `/routines/order`                                          | Reorder: `{routineIds}` listing every routine once                     |
| GET    | `/routines/{id}`                                           | One routine                                                            |
| PUT    | `/routines/{id}`                                           | Replace `{name, description, workoutIds}` (ordered; `[]` empties it)   |
| DELETE | `/routines/{id}`                                           | Remove a routine (its workouts stay)                                   |
| GET    | `/sessions?year=&month=&day=&desc=`                        | Stored sessions, all or of a year / month / date (month needs year, day needs month), by date, newest first unless `desc=false`; *paged* |
| GET    | `/sessions/{date}`                                         | One date's session; unsaved empty session (`id` 0) if none yet         |
| POST   | `/sessions/{date}/workouts`                                | Append `{workoutIds}` (picked, or a routine's); creates the session    |
| DELETE | `/sessions/{date}/workouts/{workoutId}`                    | Take a workout out of the session                                      |
| GET    | `/fatigue?from=&to=`                                       | Per date with logs: `{muscle: Σ volume}` over that date's logged sets  |
| POST   | `/advices`                                                 | Add `{title, description, conditions, category, status}`               |
| GET    | `/advices`                                                 | All your advices, newest first                                         |
| PUT    | `/advices/{id}/status`                                     | Move an advice to `{status}`                                           |
| DELETE | `/advices/{id}`                                            | Remove an advice                                                       |

Physical profiles and goals are never edited: each save adds a row, and earlier rows
are kept as history. "On `{date}`" means the latest row created by the end of
that day, in UTC. Journeys store no progress; the app computes it from
`/nutrition/days` between `startDate` and `tillDate`.

Workouts follow the food catalog: `userId` null is an app default workout (seeded,
read-only); sets, logs, notes and percentage drops are per user, also on default
workouts. `muscleCode` is one of `chest`, `back`, `frontDeltoid`, `medialDeltoid`,
`rearDeltoid`, `biceps`, `triceps`, `forearms`, `abdominals`, `obliques`, `glutes`,
`quadriceps`, `hamstrings`, `calves`, `traps`, `lats`, `neck`, `lowerBack`, `hipFlexors`,
`adductors`, `abductors`. Advice `status` is `onGoing`, `worked` or `notWorked`;
`category` is `NUTRITION`, `HYDRATION`, `TRAINING`, `RECOVERY_SLEEP`, `WEIGHT_MANAGEMENT`,
`HEALTH_WELLNESS`, `ACTIVITY`, `MENTAL_WELLNESS`, `HABITS`, `SUPPLEMENTS` or `PERFORMANCE`.
Fatigue-adjusted reps and progression are computed in the app.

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
