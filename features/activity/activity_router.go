package activity

import "net/http"

var activityRoutes = http.NewServeMux()

// GetActivityRoutes registers the feature's routes on its controller instance.
func GetActivityRoutes() *http.ServeMux {
	activityRoutes.HandleFunc("POST /steps/sync", ActivityControllerInstance.SyncSteps)
	activityRoutes.HandleFunc("GET /steps", ActivityControllerInstance.ListActivities)
	return activityRoutes
}
