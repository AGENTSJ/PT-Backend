package activity

import "net/http"

var activityRoutes = http.NewServeMux()

// GetActivityRoutes wires the activity feature's repository, service,
// controller and routes.
func GetActivityRoutes() *http.ServeMux {
	activityController := NewActivityController(NewActivityService(NewActivityRepository()))

	activityRoutes.HandleFunc("POST /steps/sync", activityController.SyncSteps)
	activityRoutes.HandleFunc("GET /steps", activityController.ListActivities)
	return activityRoutes
}
