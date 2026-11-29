package routinesandsessions

import "net/http"

var routinesAndSessionsRoutes = http.NewServeMux()

// GetRoutinesAndSessionsRoutes registers the feature's routes on its controller instance.
func GetRoutinesAndSessionsRoutes() *http.ServeMux {
	routinesAndSessionsRoutes.HandleFunc("POST /routines", RoutinesAndSessionsControllerInstance.CreateRoutine)
	routinesAndSessionsRoutes.HandleFunc("GET /routines", RoutinesAndSessionsControllerInstance.ListRoutines)
	routinesAndSessionsRoutes.HandleFunc("PUT /routines/order", RoutinesAndSessionsControllerInstance.ReorderRoutines)
	routinesAndSessionsRoutes.HandleFunc("GET /routines/{id}", RoutinesAndSessionsControllerInstance.GetRoutine)
	routinesAndSessionsRoutes.HandleFunc("PUT /routines/{id}", RoutinesAndSessionsControllerInstance.UpdateRoutine)
	routinesAndSessionsRoutes.HandleFunc("DELETE /routines/{id}", RoutinesAndSessionsControllerInstance.DeleteRoutine)

	routinesAndSessionsRoutes.HandleFunc("GET /sessions", RoutinesAndSessionsControllerInstance.ListSessions)
	routinesAndSessionsRoutes.HandleFunc("GET /sessions/{date}", RoutinesAndSessionsControllerInstance.GetSession)
	routinesAndSessionsRoutes.HandleFunc("POST /sessions/{date}/workouts", RoutinesAndSessionsControllerInstance.AddSessionWorkouts)
	routinesAndSessionsRoutes.HandleFunc("DELETE /sessions/{date}/workouts/{workoutId}", RoutinesAndSessionsControllerInstance.RemoveSessionWorkout)
	return routinesAndSessionsRoutes
}
