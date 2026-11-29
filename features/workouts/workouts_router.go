package workouts

import "net/http"

var workoutsRoutes = http.NewServeMux()

// GetWorkoutsRoutes registers the feature's routes on its controller instance.
func GetWorkoutsRoutes() *http.ServeMux {
	workoutsRoutes.HandleFunc("POST /workouts", WorkoutsControllerInstance.CreateWorkout)
	workoutsRoutes.HandleFunc("GET /workouts", WorkoutsControllerInstance.ListWorkouts)
	workoutsRoutes.HandleFunc("GET /workouts/{id}", WorkoutsControllerInstance.GetWorkout)
	workoutsRoutes.HandleFunc("PUT /workouts/{id}", WorkoutsControllerInstance.UpdateWorkout)
	workoutsRoutes.HandleFunc("DELETE /workouts/{id}", WorkoutsControllerInstance.DeleteWorkout)
	workoutsRoutes.HandleFunc("PUT /workouts/{id}/note", WorkoutsControllerInstance.SaveNote)
	workoutsRoutes.HandleFunc("PUT /workouts/{id}/percentage-drop", WorkoutsControllerInstance.SetPercentageDrop)
	workoutsRoutes.HandleFunc("DELETE /workouts/{id}/percentage-drop", WorkoutsControllerInstance.ResetPercentageDrop)

	workoutsRoutes.HandleFunc("POST /sets", WorkoutsControllerInstance.CreateSet)
	workoutsRoutes.HandleFunc("GET /sets", WorkoutsControllerInstance.ListSets)
	workoutsRoutes.HandleFunc("PUT /sets/{id}", WorkoutsControllerInstance.UpdateSet)
	workoutsRoutes.HandleFunc("DELETE /sets/{id}", WorkoutsControllerInstance.DeleteSet)
	workoutsRoutes.HandleFunc("PUT /sets/{id}/logs/{date}", WorkoutsControllerInstance.LogSet)
	workoutsRoutes.HandleFunc("DELETE /sets/{id}/logs/{date}", WorkoutsControllerInstance.DeleteSetLog)

	workoutsRoutes.HandleFunc("GET /fatigue", WorkoutsControllerInstance.ListDailyFatigue)
	return workoutsRoutes
}
