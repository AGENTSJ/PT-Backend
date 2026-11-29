package routinesandsessions

import "net/http"

var routinesRoutes = http.NewServeMux()

// GetRoutinesRoutes serves /routines (mounted at "/routines").
func GetRoutinesRoutes() *http.ServeMux {
	routinesRoutes.HandleFunc("POST /{$}", RoutinesAndSessionsControllerInstance.CreateRoutine)
	routinesRoutes.HandleFunc("GET /{$}", RoutinesAndSessionsControllerInstance.ListRoutines)
	routinesRoutes.HandleFunc("PUT /order", RoutinesAndSessionsControllerInstance.ReorderRoutines)
	routinesRoutes.HandleFunc("GET /{id}", RoutinesAndSessionsControllerInstance.GetRoutine)
	routinesRoutes.HandleFunc("PUT /{id}", RoutinesAndSessionsControllerInstance.UpdateRoutine)
	routinesRoutes.HandleFunc("DELETE /{id}", RoutinesAndSessionsControllerInstance.DeleteRoutine)
	return routinesRoutes
}

var sessionsRoutes = http.NewServeMux()

// GetSessionsRoutes serves /sessions (mounted at "/sessions").
func GetSessionsRoutes() *http.ServeMux {
	sessionsRoutes.HandleFunc("GET /{$}", RoutinesAndSessionsControllerInstance.ListSessions)
	sessionsRoutes.HandleFunc("GET /{date}", RoutinesAndSessionsControllerInstance.GetSession)
	sessionsRoutes.HandleFunc("POST /{date}/workouts", RoutinesAndSessionsControllerInstance.AddSessionWorkouts)
	sessionsRoutes.HandleFunc("DELETE /{date}/workouts/{workoutId}", RoutinesAndSessionsControllerInstance.RemoveSessionWorkout)
	return sessionsRoutes
}
