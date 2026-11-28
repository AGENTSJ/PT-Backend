// Package apperror defines AppError, the error type every layer returns when
// a request should fail with a specific status and message.
//
//	return nil, apperror.NotFound("Food not found")
//	return apperror.FromDB(err, "Food") // in repositories
//
// Controllers pass any error to httpx.Fail, which turns it into the response.
// Errors that are not AppErrors become a 500 with a generic message.
package apperror

import (
	"fmt"
	"net/http"
)

// Code is the machine-readable error code sent to clients. Add one only when
// a new kind of failure needs its own handling on the client.
type Code string

const (
	CodeBadRequest   Code = "BAD_REQUEST"
	CodeValidation   Code = "VALIDATION_FAILED"
	CodeUnauthorized Code = "UNAUTHORIZED"
	// CodeNotRegistered: the token is valid but no user has its subject yet.
	// The client shows profile completion and calls POST /user/me.
	CodeNotRegistered Code = "USER_NOT_REGISTERED"
	CodeNotFound      Code = "NOT_FOUND"
	CodeConflict      Code = "CONFLICT"
	CodeTimeout       Code = "TIMEOUT"
	CodeInternal      Code = "INTERNAL"
	CodeUnavailable   Code = "SERVICE_UNAVAILABLE"
)

type AppError struct {
	Status  int               // HTTP status
	Code    Code              // sent to the client
	Message string            // sent to the client
	Fields  map[string]string // field → message, for validation errors
	Err     error             // underlying cause; logged, never sent to the client
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error { return e.Err }

// Wrap attaches the underlying cause, for logging.
func (e *AppError) Wrap(err error) *AppError {
	e.Err = err
	return e
}

func BadRequest(message string) *AppError {
	return &AppError{Status: http.StatusBadRequest, Code: CodeBadRequest, Message: message}
}

func Validation(fields map[string]string) *AppError {
	return &AppError{Status: http.StatusBadRequest, Code: CodeValidation, Message: "Validation failed", Fields: fields}
}

// Unauthorized means the caller isn't signed in (or their credentials are invalid).
func Unauthorized(message string) *AppError {
	return &AppError{Status: http.StatusUnauthorized, Code: CodeUnauthorized, Message: message}
}

// NotRegistered means the caller signed in with Auth0 but hasn't completed
// registration (POST /user/me).
func NotRegistered(message string) *AppError {
	return &AppError{Status: http.StatusForbidden, Code: CodeNotRegistered, Message: message}
}

func NotFound(message string) *AppError {
	return &AppError{Status: http.StatusNotFound, Code: CodeNotFound, Message: message}
}

func Conflict(message string) *AppError {
	return &AppError{Status: http.StatusConflict, Code: CodeConflict, Message: message}
}

func Timeout(message string) *AppError {
	return &AppError{Status: http.StatusGatewayTimeout, Code: CodeTimeout, Message: message}
}

func Unavailable(message string) *AppError {
	return &AppError{Status: http.StatusServiceUnavailable, Code: CodeUnavailable, Message: message}
}

// Internal hides err from the client behind a generic message.
func Internal(err error) *AppError {
	return &AppError{Status: http.StatusInternalServerError, Code: CodeInternal, Message: "Something went wrong", Err: err}
}
