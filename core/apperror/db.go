package apperror

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// FromDB turns a pgx/Postgres error into the matching AppError. entity is
// used in messages, e.g. FromDB(err, "Food") gives "Food not found".
// Use it in repositories on every error returned by a query:
//
//	if err != nil {
//	    return nil, apperror.FromDB(err, "Food")
//	}
//
// nil stays nil, and errors that are already AppErrors pass through.
func FromDB(err error, entity string) error {
	if err == nil {
		return nil
	}
	var appErr *AppError
	if errors.As(err, &appErr) {
		return err
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return NotFound(entity + " not found").Wrap(err)
	}
	// Deadline hit, or the client went away mid-query.
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return Timeout("Request timed out").Wrap(err)
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		// SQLSTATE codes: https://www.postgresql.org/docs/current/errcodes-appendix.html
		switch {
		case pgErr.Code == "23505": // unique_violation
			return Conflict(entity + " already exists").Wrap(err)
		case pgErr.Code == "23503": // foreign_key_violation
			if strings.Contains(pgErr.Detail, "is still referenced") {
				return Conflict(entity + " is in use and cannot be removed").Wrap(err)
			}
			return BadRequest("Referenced record does not exist").Wrap(err)
		case pgErr.Code == "23502", pgErr.Code == "23514", strings.HasPrefix(pgErr.Code, "22"):
			// not_null, check, and data exceptions (bad number/date/text)
			return BadRequest("Invalid " + strings.ToLower(entity) + " data").Wrap(err)
		case pgErr.Code == "40001", pgErr.Code == "40P01": // serialization failure, deadlock
			return Conflict("Request conflicted with another update, please retry").Wrap(err)
		case pgErr.Code == "57014": // query_canceled (statement timeout)
			return Timeout("Request timed out").Wrap(err)
		case strings.HasPrefix(pgErr.Code, "08"), pgErr.Code == "53300", pgErr.Code == "57P01":
			// connection errors, too many connections, server shutting down
			return Unavailable("Database unavailable").Wrap(err)
		}
	}

	var connErr *pgconn.ConnectError
	if errors.As(err, &connErr) {
		return Unavailable("Database unavailable").Wrap(err)
	}

	return Internal(err)
}
