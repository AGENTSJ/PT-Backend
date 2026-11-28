package workouts

import "net/http"

var workoutsRoutes = http.NewServeMux()

// GetWorkoutsRoutes wires the workouts feature's repository, service,
// controller and routes. Paths are full (mounted without a prefix).
func GetWorkoutsRoutes() *http.ServeMux {
	workoutsController := NewWorkoutsController(NewWorkoutsService(NewWorkoutsRepository()))

	workoutsRoutes.HandleFunc("POST /workouts", workoutsController.CreateWorkout)
	workoutsRoutes.HandleFunc("GET /workouts", workoutsController.ListWorkouts)
	workoutsRoutes.HandleFunc("GET /workouts/{id}", workoutsController.GetWorkout)
	workoutsRoutes.HandleFunc("PUT /workouts/{id}", workoutsController.UpdateWorkout)
	workoutsRoutes.HandleFunc("DELETE /workouts/{id}", workoutsController.DeleteWorkout)
	workoutsRoutes.HandleFunc("PUT /workouts/{id}/note", workoutsController.SaveNote)
	workoutsRoutes.HandleFunc("PUT /workouts/{id}/percentage-drop", workoutsController.SetPercentageDrop)
	workoutsRoutes.HandleFunc("DELETE /workouts/{id}/percentage-drop", workoutsController.ResetPercentageDrop)

	workoutsRoutes.HandleFunc("POST /sets", workoutsController.CreateSet)
	workoutsRoutes.HandleFunc("GET /sets", workoutsController.ListSets)
	workoutsRoutes.HandleFunc("PUT /sets/{id}", workoutsController.UpdateSet)
	workoutsRoutes.HandleFunc("DELETE /sets/{id}", workoutsController.DeleteSet)
	workoutsRoutes.HandleFunc("PUT /sets/{id}/logs/{date}", workoutsController.LogSet)
	workoutsRoutes.HandleFunc("DELETE /sets/{id}/logs/{date}", workoutsController.DeleteSetLog)

	workoutsRoutes.HandleFunc("GET /fatigue", workoutsController.ListDailyFatigue)
	return workoutsRoutes
}
