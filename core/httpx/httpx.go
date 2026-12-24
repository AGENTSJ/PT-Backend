// Package httpx holds small HTTP helpers shared by all features.
package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"time"

	"pt/core/apperror"
)

// Decode reads a JSON request body (max 1 MB) into v and rejects unknown
// fields. Failures come back as AppErrors with client-friendly messages.
func Decode(w http.ResponseWriter, r *http.Request, v any) error {
	return DecodeMax(w, r, v, 1<<20)
}

// DecodeMax is Decode with a body limit of maxBytes, for the few endpoints
// that take more than 1 MB (e.g. a bulk sync upload).
func DecodeMax(w http.ResponseWriter, r *http.Request, v any, maxBytes int64) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBytes))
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

// DecodeQuery fills the struct v points to from the URL query, matching
// parameters to fields by json name the way Decode does for bodies; fields of
// embedded structs (e.g. core.PageRequest) count as the outer struct's own.
// Missing or empty parameters leave a field as it is, so set defaults before
// calling. Fields may be string, int, bool or pointers to those. Values that
// don't parse come back as a validation error; check the rest with
// validate.Struct afterwards.
//
//	req := ListFoodsRequest{PageRequest: core.NewPageRequest()}
//	if err := httpx.DecodeQuery(r, &req); err != nil { ... }
//	if err := validate.Struct(req); err != nil { ... }
func DecodeQuery(r *http.Request, v any) error {
	fields := map[string]string{}
	decodeQueryFields(r.URL.Query(), reflect.ValueOf(v).Elem(), fields)
	if len(fields) > 0 {
		return apperror.Validation(fields)
	}
	return nil
}

func decodeQueryFields(query url.Values, structValue reflect.Value, errs map[string]string) {
	structType := structValue.Type()
	for i := 0; i < structType.NumField(); i++ {
		field := structType.Field(i)
		value := structValue.Field(i)
		if field.Anonymous && field.Type.Kind() == reflect.Struct {
			decodeQueryFields(query, value, errs)
			continue
		}
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if !field.IsExported() || name == "" || name == "-" {
			continue
		}
		raw := query.Get(name)
		if raw == "" {
			continue
		}

		// A pointer field gets a new value to point at.
		target := value
		if field.Type.Kind() == reflect.Pointer {
			target = reflect.New(field.Type.Elem()).Elem()
		}
		switch target.Kind() {
		case reflect.String:
			target.SetString(raw)
		case reflect.Int:
			// 32 bits is plenty for query numbers and keeps sums like
			// (page-1)*limit from overflowing.
			n, err := strconv.ParseInt(raw, 10, 32)
			if err != nil {
				errs[name] = "must be a whole number"
				continue
			}
			target.SetInt(n)
		case reflect.Bool:
			b, err := strconv.ParseBool(raw)
			if err != nil {
				errs[name] = "must be true or false"
				continue
			}
			target.SetBool(b)
		default:
			panic("httpx.DecodeQuery: unsupported field type " + field.Type.String()) // a programming bug
		}
		if field.Type.Kind() == reflect.Pointer {
			value.Set(target.Addr())
		}
	}
}
