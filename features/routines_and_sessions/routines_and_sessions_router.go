package routinesandsessions

import (
	"net/http"

	"pt/features/workouts"
)

var routinesAndSessionsRoutes = http.NewServeMux()

// GetRoutinesAndSessionsRoutes wires the routines-and-sessions feature's
// repository, service, controller and routes. Paths are full (mounted
// without a prefix).
func GetRoutinesAndSessionsRoutes() *http.ServeMux {
	workoutsService := workouts.NewWorkoutsService(workouts.NewWorkoutsRepository())
	routinesAndSessionsController := NewRoutinesAndSessionsController(NewRoutinesAndSessionsService(NewRoutinesAndSessionsRepository(), workoutsService))

	routinesAndSessionsRoutes.HandleFunc("POST /routines", routinesAndSessionsController.CreateRoutine)
	routinesAndSessionsRoutes.HandleFunc("GET /routines", routinesAndSessionsController.ListRoutines)
	routinesAndSessionsRoutes.HandleFunc("PUT /routines/order", routinesAndSessionsController.ReorderRoutines)
	routinesAndSessionsRoutes.HandleFunc("GET /routines/{id}", routinesAndSessionsController.GetRoutine)
	routinesAndSessionsRoutes.HandleFunc("PUT /routines/{id}", routinesAndSessionsController.UpdateRoutine)
	routinesAndSessionsRoutes.HandleFunc("DELETE /routines/{id}", routinesAndSessionsController.DeleteRoutine)

	routinesAndSessionsRoutes.HandleFunc("GET /sessions", routinesAndSessionsController.ListSessions)
	routinesAndSessionsRoutes.HandleFunc("GET /sessions/{date}", routinesAndSessionsController.GetSession)
	routinesAndSessionsRoutes.HandleFunc("POST /sessions/{date}/workouts", routinesAndSessionsController.AddSessionWorkouts)
	routinesAndSessionsRoutes.HandleFunc("DELETE /sessions/{date}/workouts/{workoutId}", routinesAndSessionsController.RemoveSessionWorkout)
	return routinesAndSessionsRoutes
}
