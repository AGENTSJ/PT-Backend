package httpx

import (
	"encoding/json"
	"errors"
	"net/http"

	"pt/core/apperror"
	"pt/core/logger"
)

// Response is the shape of every API response. All keys are always present
// (null when empty) so clients can parse it with one fixed model.
//
//	{"success": true,  "code": null, "message": "Food created", "data": {...}, "errors": null}
//	{"success": false, "code": "VALIDATION_FAILED", "message": "Validation failed",
//	 "data": null, "errors": {"name": "is required"}}
type Response struct {
	Success bool              `json:"success"`
	Code    *apperror.Code    `json:"code"`    // null on success
	Message string            `json:"message"` // for humans; clients branch on Code
	Data    any               `json:"data"`
	Errors  map[string]string `json:"errors"` // field → message, for validation errors
}

// OK writes a successful response.
func OK(w http.ResponseWriter, status int, message string, data any) {
	write(w, status, Response{Success: true, Message: message, Data: data})
}

// Fail writes err as an error response. An AppError keeps its status, code
// and message; any other error becomes a 500 with a generic message. For 5xx
// errors the underlying cause is logged; it is never sent to the client.
func Fail(w http.ResponseWriter, err error) {
	var e *apperror.AppError
	if !errors.As(err, &e) {
		e = apperror.Internal(err)
	}
	if e.Status >= 500 {
		logger.Error(e.Message, "code", e.Code, "error", e.Err)
	}
	write(w, e.Status, Response{Success: false, Code: &e.Code, Message: e.Message, Errors: e.Fields})
}

func write(w http.ResponseWriter, status int, res Response) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(res); err != nil {
		logger.Error("write json response", "error", err)
	}
}
