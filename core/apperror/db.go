package apperror

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"net"
	"strings"

	mssql "github.com/microsoft/go-mssqldb"
)

// FromDB turns a database/SQL Server error into the matching AppError. entity
// is used in messages, e.g. FromDB(err, "Food") gives "Food not found".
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

	if errors.Is(err, sql.ErrNoRows) {
		return NotFound(entity + " not found").Wrap(err)
	}
	// Deadline hit, or the client went away mid-query.
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return Timeout("Request timed out").Wrap(err)
	}

	var msErr mssql.Error
	if errors.As(err, &msErr) {
		// Error numbers: https://learn.microsoft.com/sql/relational-databases/errors-events/database-engine-events-and-errors
		switch msErr.Number {
		case 2627, 2601: // unique constraint, unique index
			return Conflict(entity + " already exists").Wrap(err)
		case 547: // foreign key or check constraint; only the message tells which
			switch {
			case strings.Contains(msErr.Message, "REFERENCE constraint"):
				// Deleting a row that other rows still point at.
				return Conflict(entity + " is in use and cannot be removed").Wrap(err)
			case strings.Contains(msErr.Message, "FOREIGN KEY constraint"):
				return BadRequest("Referenced record does not exist").Wrap(err)
			default: // CHECK constraint
				return BadRequest("Invalid " + strings.ToLower(entity) + " data").Wrap(err)
			}
		case 515, // NULL into a NOT NULL column
			2628, 8152, // string too long for its column
			220, 232, 8115, // arithmetic overflow
			241, 242, 245, 8114, // bad date, number or text conversion
			13609: // invalid JSON
			return BadRequest("Invalid " + strings.ToLower(entity) + " data").Wrap(err)
		case 1205, 3960: // deadlock victim, snapshot update conflict
			return Conflict("Request conflicted with another update, please retry").Wrap(err)
		case 1222: // lock request timeout
			return Timeout("Request timed out").Wrap(err)
		case 4060, 18456, 40613: // database unavailable, login failed, Azure database unavailable
			return Unavailable("Database unavailable").Wrap(err)
		}
	}

	var netErr net.Error
	if errors.Is(err, driver.ErrBadConn) || errors.As(err, &netErr) {
		return Unavailable("Database unavailable").Wrap(err)
	}

	return Internal(err)
}
