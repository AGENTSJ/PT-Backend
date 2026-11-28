// Package httpx holds small HTTP helpers shared by all features.
package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"time"

	"pt/core/apperror"
)

// Decode reads a JSON request body (max 1 MB) into v and rejects unknown
// fields. Failures come back as AppErrors with client-friendly messages.
func Decode(w http.ResponseWriter, r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	err := dec.Decode(v)
	if err == nil {
		return nil
	}

	var syntaxErr *json.SyntaxError
	var typeErr *json.UnmarshalTypeError
	var tooLargeErr *http.MaxBytesError
	switch {
	case errors.Is(err, io.EOF):
		return apperror.BadRequest("Request body is empty")
	case errors.As(err, &syntaxErr), errors.Is(err, io.ErrUnexpectedEOF):
		return apperror.BadRequest("Request body is not valid JSON").Wrap(err)
	case errors.As(err, &tooLargeErr):
		return apperror.BadRequest("Request body is too large").Wrap(err)
	case errors.As(err, &typeErr):
		if typeErr.Field == "" {
			return apperror.BadRequest("Request body must be a JSON object").Wrap(err)
		}
		return apperror.Validation(map[string]string{
			typeErr.Field: "must be " + jsonTypeName(typeErr.Type.Kind()),
		}).Wrap(err)
	case strings.HasPrefix(err.Error(), "json: unknown field "):
		// encoding/json has no typed error for this one.
		field := strings.Trim(strings.TrimPrefix(err.Error(), "json: unknown field "), `"`)
		return apperror.Validation(map[string]string{field: "is not allowed"}).Wrap(err)
	}
	return apperror.BadRequest("Invalid request body").Wrap(err)
}

func jsonTypeName(k reflect.Kind) string {
	switch k {
	case reflect.String:
		return "a string"
	case reflect.Bool:
		return "true or false"
	case reflect.Slice, reflect.Array:
		return "a list"
	case reflect.Struct, reflect.Map:
		return "an object"
	}
	return "a number" // all int, uint and float kinds
}

// PathInt64 reads an int64 path parameter, e.g. {id} in "GET /foods/{id}".
func PathInt64(r *http.Request, name string) (int64, error) {
	v, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil {
		return 0, apperror.BadRequest("Invalid " + name)
	}
	return v, nil
}

// QueryInt64 reads a required int64 query parameter, e.g. ?workoutId=3.
func QueryInt64(r *http.Request, name string) (int64, error) {
	v, err := strconv.ParseInt(r.URL.Query().Get(name), 10, 64)
	if err != nil {
		return 0, apperror.BadRequest("Invalid " + name)
	}
	return v, nil
}

// PathDate reads a yyyy-MM-dd path parameter, e.g. {date} in "GET /days/{date}".
// The result is midnight UTC.
func PathDate(r *http.Request, name string) (time.Time, error) {
	return parseDate(name, r.PathValue(name))
}

// QueryDate reads a required yyyy-MM-dd query parameter, e.g. ?from=2026-11-01.
// The result is midnight UTC.
func QueryDate(r *http.Request, name string) (time.Time, error) {
	return parseDate(name, r.URL.Query().Get(name))
}

func parseDate(name, value string) (time.Time, error) {
	t, err := time.Parse(time.DateOnly, value)
	if err != nil {
		return time.Time{}, apperror.BadRequest("Invalid " + name + ", expected yyyy-MM-dd")
	}
	return t, nil
}
