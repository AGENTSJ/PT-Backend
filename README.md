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

`/nutrition`, `/user-physical-profile`, `/journey-and-goals`, `/workouts`, `/sets`,
`/fatigue`, `/routines`, `/sessions` and `/advices` routes are behind `user.Authenticate`, which puts the caller's
`auth.AuthUser` (id, authId, name, email, role) in the request context;
controllers read it with `auth.UserFromRequest(r)`. Until JWT verification is
added, the middleware loads that user from an `X-User-ID` header (401 if it is
missing or unknown). Dates are `yyyy-MM-dd`. `{mealCode}` is one of
`BreakFast`, `MorningSnacks`, `Lunch`, `EveningSnacks`, `Dinner`.

| Method | Path                                                       | Description                                                            |
| ------ | ---------------------------------------------------------- | ---------------------------------------------------------------------- |
| GET    | `/health`                                                  | Liveness plus a database ping                                          |
| POST   | `/user/users`                                              | Create a user                                                          |
| GET    | `/user/users/{id}`                                         | Get a user                                                             |
| POST   | `/nutrition/foods`                                         | Add a food (servings, macros and micros per 100 g) to the catalog      |
| GET    | `/nutrition/foods?search=`                                 | List active foods, or search them by name                              |
| GET    | `/nutrition/foods/{id}`                                    | Get a food                                                             |
| DELETE | `/nutrition/foods/{id}`                                    | Remove a food from the catalog (soft delete; logged days keep it)      |
| GET    | `/nutrition/days?from=&to=`                                | Stored days in a range (max 366 days), with meals and logged foods     |
| GET    | `/nutrition/days/{date}`                                   | One day; an unsaved empty day (`id` 0) if nothing is logged yet        |
| GET    | `/nutrition/days/{date}/meals/{mealCode}/suggestions`      | Foods eaten in this meal over the previous 5 days, else the catalog    |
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
| POST   | `/journey-and-goals/journeys/{id}/stop`                    | End as `Failed` with `{tillDate, stoppingReason}`                      |
| POST   | `/journey-and-goals/journeys/{id}/complete`                | End as `Succeeded` with `{tillDate}`                                   |
| DELETE | `/journey-and-goals/journeys/{id}`                         | Remove an ended journey                                                |
| POST   | `/workouts`                                                | Add a custom workout `{name, description, imageUrl, volumes:[{muscleCode, volume}]}` |
| GET    | `/workouts?search=`                                        | Active default + custom workouts (with volumes, `activeSetCount`), or search by name |
| GET    | `/workouts/{id}`                                           | Workout with your `note` and `percentageDrop`                          |
| PUT    | `/workouts/{id}`                                           | Replace a custom workout's definition and volumes                      |
| DELETE | `/workouts/{id}`                                           | Remove a custom workout (soft delete; routines hide it, sessions keep it) |
| PUT    | `/workouts/{id}/note`                                      | Save your note `{note}`; blank removes it                               |
| PUT    | `/workouts/{id}/percentage-drop`                           | Save `{percentageDrop}` (0 to <100)                                     |
| DELETE | `/workouts/{id}/percentage-drop`                           | Back to the app default (`percentageDrop` null)                        |
| POST   | `/sets`                                                    | Add a set `{workoutId, value}` (kg); weights are unique per workout   |
| GET    | `/sets?workoutId=`                                         | Your sets of a workout, lightest first, with logs and `pr`             |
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
| GET    | `/sessions?from=&to=`                                      | Stored sessions in a range (max 366 days), newest first                |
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
