// Package validate checks request structs using `validate:"..."` struct tags
// (github.com/go-playground/validator). Errors use the json field names.
//
//	type CreateFoodRequest struct {
//	    Name     string                 `json:"name"     validate:"notblank"`
//	    Servings []CreateServingRequest `json:"servings" validate:"dive"`
//	}
//
//	if err := validate.Struct(req); err != nil {
//	    httpx.Fail(w, err) // 400 VALIDATION_FAILED with
//	    // "errors": {"name": "is required", "servings[0].quantity": "must be greater than 0"}
//	}
package validate

import (
	"errors"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/go-playground/validator/v10/non-standard/validators"

	"pt/core/apperror"
)

// One shared instance: the validator caches each struct's rules, so it must
// be reused rather than created per request.
var v = newValidator()

// embeddedName stands in for an embedded struct (one without a json name) in
// field paths, so Struct can drop it.
const embeddedName = "<embedded>"

func newValidator() *validator.Validate {
	v := validator.New(validator.WithRequiredStructEnabled())

	// Report fields by their json name ("servingsName"), not the Go name.
	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "-" {
			return ""
		}
		if name == "" && f.Anonymous {
			return embeddedName // dropped from paths in Struct
		}
		return name
	})

	// notblank: like required, but "   " also fails.
	if err := v.RegisterValidation("notblank", validators.NotBlank); err != nil {
		panic(err)
	}
	return v
}

// Struct validates s. It returns nil if s is valid, otherwise an
// apperror.Validation whose Fields map each field path to its message.
func Struct(s any) error {
	err := v.Struct(s)
	if err == nil {
		return nil
	}

	var fieldErrs validator.ValidationErrors
	if !errors.As(err, &fieldErrs) {
		panic(err) // s was nil or not a struct: a programming bug
	}

	fields := make(map[string]string, len(fieldErrs))
	for _, fe := range fieldErrs {
		// Namespace is "CreateFoodRequest.servings[0].quantity"; drop the type name.
		_, path, _ := strings.Cut(fe.Namespace(), ".")
		// Fields of an embedded struct (e.g. core.PageRequest) are reported as
		// the outer struct's own, as encoding/json treats them: "limit", not
		// "PageRequest.limit".
		path = strings.ReplaceAll(path, embeddedName+".", "")
		fields[path] = message(fe)
	}
	return apperror.Validation(fields)
}

// message turns a failed rule into text. Add a case when you start using a
// new tag.
func message(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required", "notblank":
		return "is required"
	case "required_with":
		// Param is the other field's Go name ("Month"); show it like its json name.
		return "is required when " + strings.ToLower(fe.Param()[:1]) + fe.Param()[1:] + " is set"
	case "gt":
		return "must be greater than " + fe.Param()
	case "gte":
		return "must be at least " + fe.Param()
	case "lt":
		return "must be less than " + fe.Param()
	case "lte":
		return "must be at most " + fe.Param()
	case "min":
		return "must be at least " + fe.Param() + unit(fe)
	case "max":
		return "must be at most " + fe.Param() + unit(fe)
	case "len":
		return "must be exactly " + fe.Param() + unit(fe)
	case "oneof":
		return "must be one of: " + fe.Param()
	case "unique":
		return "must not contain duplicates"
	case "datetime":
		if fe.Param() == "2006-01-02" {
			return "must be a date (yyyy-MM-dd)"
		}
		return "must be a date and time (RFC 3339, e.g. 2026-12-24T10:00:00Z)"
	case "uuid":
		return "must be a UUID"
	case "email":
		return "must be a valid email"
	case "url":
		return "must be a valid URL"
	}
	return "is invalid"
}

// unit says what min/max/len count: characters for strings, items for lists.
func unit(fe validator.FieldError) string {
	switch fe.Kind() {
	case reflect.String:
		return " characters"
	case reflect.Slice, reflect.Array, reflect.Map:
		return " items"
	}
	return ""
}
