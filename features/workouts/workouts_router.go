package workouts

import "net/http"

var workoutsRoutes = http.NewServeMux()

// GetWorkoutsRoutes serves /workouts (mounted at "/workouts").
func GetWorkoutsRoutes() *http.ServeMux {
	workoutsRoutes.HandleFunc("POST /{$}", WorkoutsControllerInstance.CreateWorkout)
	workoutsRoutes.HandleFunc("GET /{$}", WorkoutsControllerInstance.ListWorkouts)
	workoutsRoutes.HandleFunc("GET /{id}", WorkoutsControllerInstance.GetWorkout)
	workoutsRoutes.HandleFunc("PUT /{id}", WorkoutsControllerInstance.UpdateWorkout)
	workoutsRoutes.HandleFunc("DELETE /{id}", WorkoutsControllerInstance.DeleteWorkout)
	workoutsRoutes.HandleFunc("PUT /{id}/note", WorkoutsControllerInstance.SaveNote)
	workoutsRoutes.HandleFunc("PUT /{id}/percentage-drop", WorkoutsControllerInstance.SetPercentageDrop)
	workoutsRoutes.HandleFunc("DELETE /{id}/percentage-drop", WorkoutsControllerInstance.ResetPercentageDrop)
	return workoutsRoutes
}

var setsRoutes = http.NewServeMux()

// GetSetsRoutes serves /sets (mounted at "/sets").
func GetSetsRoutes() *http.ServeMux {
	setsRoutes.HandleFunc("POST /{$}", WorkoutsControllerInstance.CreateSet)
	setsRoutes.HandleFunc("GET /{$}", WorkoutsControllerInstance.ListSets)
	setsRoutes.HandleFunc("PUT /{id}", WorkoutsControllerInstance.UpdateSet)
	setsRoutes.HandleFunc("DELETE /{id}", WorkoutsControllerInstance.DeleteSet)
	setsRoutes.HandleFunc("PUT /{id}/logs/{date}", WorkoutsControllerInstance.LogSet)
	setsRoutes.HandleFunc("DELETE /{id}/logs/{date}", WorkoutsControllerInstance.DeleteSetLog)
	return setsRoutes
}

var fatigueRoutes = http.NewServeMux()

// GetFatigueRoutes serves /fatigue (mounted at "/fatigue").
func GetFatigueRoutes() *http.ServeMux {
	fatigueRoutes.HandleFunc("GET /{$}", WorkoutsControllerInstance.ListDailyFatigue)
	return fatigueRoutes
}
