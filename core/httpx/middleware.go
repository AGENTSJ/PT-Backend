package httpx

import (
	"fmt"
	"net/http"
	"runtime/debug"
	"time"

	"pt/core/apperror"
	"pt/core/logger"
)

// RequestLogger logs one line per request. The level follows the status:
// 2xx/3xx → SUCCESS, 4xx → WARN, 5xx → ERROR.
func RequestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)

		level := logger.LevelSuccess
		switch {
		case rec.status >= 500:
			level = logger.LevelError
		case rec.status >= 400:
			level = logger.LevelWarn
		}
		logger.Log(level, "http request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration", time.Since(start).String(),
		)
	})
}

// Recover turns a panic in a handler into a 500 response and logs the stack.
func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if p := recover(); p != nil {
				if p == http.ErrAbortHandler {
					panic(p)
				}
				// Fail logs it, stack included.
				Fail(w, apperror.Internal(fmt.Errorf("panic: %v\n%s", p, debug.Stack())))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }
