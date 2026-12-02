---
name: go-coding-standards
description: Coding standards for the pt_backend Go service. Use whenever writing, editing, reviewing or refactoring Go code in this repo, including adding a new feature, repository, service, controller, router, model or migration.
---

# pt_backend Go coding standards

## Coding method

- **Only use abstractions when necessary.** That means the function has become
  very long, or the code is reused in many places. Until then, write it inline.
  Don't add interfaces, helpers or wrappers up front.
- **Keep it simple.** Don't use clever or "fancy" constructs (generics,
  reflection, functional chains, callback helpers) when a plain loop, `if` or
  direct call does the same job and is easier to read.
- **Performance and readability are both required.** Don't trade one away for
  the other. Pick the straightforward version that is also efficient: for
  example, avoid needless allocations, N+1 queries and repeated work.

## Project layout

- `core/` holds cross-cutting packages: `config`, `logger`, `httpx`.
- `db/` holds the app-wide pool (`db.Main`, set by `db.Connect`) and `migrations/`.
- `features/<feature>/` holds one folder per feature, with these files:
  - `<feature>_model.go`: entities and request types (with `Validate()`)
  - `<feature>_repository.go`: all SQL
  - `<feature>_service.go`: business logic
  - `<feature>_controller.go`: HTTP handlers
  - `<feature>_router.go`: one `Get<Resource>Routes()` mux per top-level path
    the feature owns (workouts has `GetWorkoutsRoutes`, `GetSetsRoutes`,
    `GetFatigueRoutes`). Routes are written without the prefix:
    `"POST /{$}"` is the bare path, `"GET /{id}"` is `/<prefix>/{id}`.
- `main_router.go` holds only one line per top-level path:
  `httpx.Mount(mainRouter, "/routines", user.Authenticate(...))`. `Mount`
  strips the prefix and serves both `/routines` and `/routines/`. Don't use
  `http.StripPrefix` directly, because a bare-prefix request gets redirected to `/`.
  The user router applies `RequireToken`/`Authenticate` per route itself.
- Leave the top-level `models/` folder alone unless asked.

## Naming

- Prefix types, variables and fields with the feature name, even though Go
  would allow shorter names: `FoodService`, `FoodServiceInstance`,
  `GetFoodRoutes`, fields `foodRepo`, `foodService`. Names should show where
  you are.

## Single instances

- Each repository, service and controller exists exactly once, as a
  package-level variable next to its type. No `NewX` constructors.
  ```go
  var foodRepository = &FoodRepository{}                               // unexported
  var FoodServiceInstance = &FoodService{foodRepo: foodRepository}     // exported
  var FoodControllerInstance = &FoodController{foodService: FoodServiceInstance}
  ```
- A feature that needs another feature's service imports that instance
  (`activity.ActivityServiceInstance`); it never builds its own. Routers and
  middleware use the instances too.

## Layers

- **Controller**: decode and validate the request, call the service, write the
  response. No business logic, no SQL.
- **Service**: business logic only. **No database code at all**: no `db`,
  `database/sql`, `tx`, `BeginTx` or `Commit`. It builds domain values (e.g. `*Food`) and
  passes them to the repository.
- **Repository**: all SQL. Each public method is one complete storage
  operation. If it writes several tables, it owns the transaction:
  ```go
  tx, err := db.Main.BeginTx(ctx, nil)
  if err != nil {
      return apperror.FromDB(err, "Food")
  }
  defer tx.Rollback() // no-op after Commit
  // ... statements on tx (tx.QueryRowContext, tx.ExecContext) ...
  return apperror.FromDB(tx.Commit(), "Food")
  ```
  Repositories take domain values, not HTTP request types.
- Use `db.Main` directly. Never pass the pool through constructors or params.

## SQL Server queries

The database is SQL Server through `database/sql` and go-mssqldb. Follow the
existing repositories:

- Parameters are `@p1`, `@p2`, …; one can be used several times in a query.
- Use the `...Context` methods (`QueryRowContext`, `QueryContext`,
  `ExecContext`). Read rows in a `for rows.Next()` loop with
  `defer rows.Close()` and check `rows.Err()`. Start list results as `[]*T{}`
  so empty lists encode as `[]`, not `null`.
- Get generated values with `OUTPUT inserted.col` (it goes before `VALUES`,
  `SELECT` or `WHERE`), not `RETURNING`.
- Upsert with `MERGE <table> WITH (HOLDLOCK) AS t ... ;` (the semicolon is
  required). For insert-if-missing, use `INSERT ... SELECT ... WHERE NOT EXISTS`
  with `WITH (UPDLOCK, HOLDLOCK)` on the subquery.
- There are no array parameters. Send ID lists with `db.IDsJSON(ids)` and read
  them with `OPENJSON(@pN)`. Send rows of several columns as a JSON array of a
  small local struct, read with `OPENJSON(@pN) WITH (...)`. `OUTPUT` rows come
  in no set order, so map new IDs back by a unique column.
- Go `time.Time` arrives as `datetimeoffset`. Compare or store it in a `DATE`
  column as `CAST(@pN AS DATE)`.
- `BIT` columns: `active = 1`, not `active`. Use `TOP n`, not `LIMIT`, and
  `OUTER APPLY`/`CROSS APPLY`, not `LATERAL`.
- Text comparisons ignore case (the database collation is case-insensitive),
  so don't wrap columns in `lower()`. `LIKE` searches escape `\ % _ [` and use
  `ESCAPE N'\'`.

## Transactions across features

- Not solved yet. Ask before introducing a tx-in-context helper or anything
  like it.

## Go conventions

- `ctx context.Context` is the first parameter of anything that does I/O. Pass
  it down; never store it in a struct; never pass nil.
- Pure functions (validation, mapping) don't take `ctx`.
- Run `gofmt`, `go build ./...` and `go vet ./...` after changes.

## Validation

- Request DTOs are validated with go-playground/validator struct tags, via
  `pt/core/validate`. Don't write hand-rolled `Validate()` methods.
  ```go
  Name     string                 `json:"name"     validate:"notblank"`
  Servings []CreateServingRequest `json:"servings" validate:"dive"`
  ```
- Controller:
  ```go
  if err := validate.Struct(req); err != nil {
      httpx.Fail(w, err) // 400 VALIDATION_FAILED with field errors
      return
  }
  ```
- Query parameters work the same way: put them in a request struct with
  json names and `validate` tags, set defaults, fill it with
  `httpx.DecodeQuery`, then `validate.Struct`. Don't parse and check query
  values by hand in the controller.
  ```go
  req := ListFoodsRequest{PageRequest: core.NewPageRequest()}
  if err := httpx.DecodeQuery(r, &req); err != nil { httpx.Fail(w, err); return }
  if err := validate.Struct(req); err != nil { httpx.Fail(w, err); return }
  ```
- Paginated lists embed `core.PageRequest` (page, limit ≤ 1000) in their
  request struct and return `core.NewPaginatedResponse(items, req.PageRequest, total)`.
- Use `notblank` (not `required`) for strings, so whitespace-only fails.
  Validation doesn't modify values; trim in the service when building the
  domain value.
- When using a new tag, add its message to `message()` in
  `core/validate/validate.go`, otherwise the client gets "is invalid".

## Responses

- Every response uses the envelope in `core/httpx/response.go`. All keys are
  always present:
  `{"success", "code", "message", "data", "errors"}`.
- Success: `httpx.OK(w, status, "Food created", data)`.
- Failure: `httpx.Fail(w, err)`. Status, code, message and field errors all
  come from the AppError (see Error handling).
- The real HTTP status is always sent; `success` mirrors it and never
  replaces it.
- `code` is what clients branch on; `message` is human text.
- Never write JSON responses by hand or with other helpers.

## Logging

- Use `pt/core/logger`: `Debug`, `Info`, `Success`, `Warn`, `Error`, with
  key/value pairs: `logger.Error("create food", "error", err)`.

## Migrations

- goose, run manually (not at app startup). Files live in `db/migrations/`
  with `-- +goose Up` / `-- +goose Down` sections.
- New migration: `goose create -s <name> sql`. Always write a working Down.

## Error handling

- Every layer returns a plain `error`. Errors meant for the client are
  `*apperror.AppError` (`pt/core/apperror`): `BadRequest`, `Validation`,
  `NotFound`, `Conflict`, `Timeout`, `Unavailable`, `Internal`. Attach the
  cause with `.Wrap(err)`.
- **Repositories** map every query error with
  `apperror.FromDB(err, "Food")`. Driver errors never leave the repository.
- **Services** return repository errors unchanged, and return AppErrors for
  business-rule failures, e.g. `apperror.Conflict("Food is inactive")`.
- **Controllers** never pick status codes. Every failure goes to
  `httpx.Fail(w, err)`. `httpx.Decode`, `httpx.PathInt64` and
  `validate.Struct` already return AppErrors.
- Any error that isn't an AppError becomes a 500 "Something went wrong". The
  cause is logged, never sent. Panics are handled the same way by `Recover`.
- Add a new `Code` or constructor only when a new kind of failure needs it.
