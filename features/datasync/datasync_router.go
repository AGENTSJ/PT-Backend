package datasync

import "net/http"

var datasyncRoutes = http.NewServeMux()

// GetDatasyncRoutes registers the bulk sync routes. The app runs down, then
// up, when the user taps Sync.
func GetDatasyncRoutes() *http.ServeMux {
	datasyncRoutes.HandleFunc("GET /down", DatasyncControllerInstance.SyncDown)
	datasyncRoutes.HandleFunc("POST /up", DatasyncControllerInstance.SyncUp)
	return datasyncRoutes
}
