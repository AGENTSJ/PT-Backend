package journeyandgoals

import "net/http"

var journeyAndGoalsRoutes = http.NewServeMux()

// GetJourneyAndGoalsRoutes wires the journey-and-goals feature's repository,
// service, controller and routes.
func GetJourneyAndGoalsRoutes() *http.ServeMux {
	journeyAndGoalsController := NewJourneyAndGoalsController(NewJourneyAndGoalsService(NewJourneyAndGoalsRepository()))

	journeyAndGoalsRoutes.HandleFunc("POST /goals", journeyAndGoalsController.CreateGoal)
	journeyAndGoalsRoutes.HandleFunc("GET /goals", journeyAndGoalsController.ListGoals)
	journeyAndGoalsRoutes.HandleFunc("GET /goals/active", journeyAndGoalsController.GetActiveGoal)
	journeyAndGoalsRoutes.HandleFunc("GET /goals/on/{date}", journeyAndGoalsController.GetGoalOn)

	journeyAndGoalsRoutes.HandleFunc("POST /journeys", journeyAndGoalsController.StartJourney)
	journeyAndGoalsRoutes.HandleFunc("GET /journeys", journeyAndGoalsController.ListJourneys)
	journeyAndGoalsRoutes.HandleFunc("GET /journeys/active", journeyAndGoalsController.GetActiveJourney)
	journeyAndGoalsRoutes.HandleFunc("POST /journeys/{id}/stop", journeyAndGoalsController.StopJourney)
	journeyAndGoalsRoutes.HandleFunc("POST /journeys/{id}/complete", journeyAndGoalsController.CompleteJourney)
	journeyAndGoalsRoutes.HandleFunc("DELETE /journeys/{id}", journeyAndGoalsController.DeleteJourney)
	return journeyAndGoalsRoutes
}
