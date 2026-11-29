package apphealth

import (
	"net/http"
	"pt/core/apperror"
	"pt/core/httpx"
	"pt/db"
)

var appHealthRoutes = http.NewServeMux()

// GetAppHealthRoutes serves /health (mounted at "/health").
func GetAppHealthRoutes() *http.ServeMux {
	appHealthRoutes.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		if err := db.Main.PingContext(r.Context()); err != nil {
			httpx.Fail(w, apperror.Unavailable("Database unavailable").Wrap(err))
			return
		}
		httpx.OK(w, http.StatusOK, "OK", map[string]string{"status": "ok"})
	})

	return appHealthRoutes
}
