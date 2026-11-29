package journeyandgoals

import "net/http"

var journeyAndGoalsRoutes = http.NewServeMux()

// GetJourneyAndGoalsRoutes registers the feature's routes on its controller instance.
func GetJourneyAndGoalsRoutes() *http.ServeMux {
	journeyAndGoalsRoutes.HandleFunc("POST /goals", JourneyAndGoalsControllerInstance.CreateGoal)
	journeyAndGoalsRoutes.HandleFunc("GET /goals", JourneyAndGoalsControllerInstance.ListGoals)
	journeyAndGoalsRoutes.HandleFunc("GET /goals/active", JourneyAndGoalsControllerInstance.GetActiveGoal)
	journeyAndGoalsRoutes.HandleFunc("GET /goals/on/{date}", JourneyAndGoalsControllerInstance.GetGoalOn)

	journeyAndGoalsRoutes.HandleFunc("POST /journeys", JourneyAndGoalsControllerInstance.StartJourney)
	journeyAndGoalsRoutes.HandleFunc("GET /journeys", JourneyAndGoalsControllerInstance.ListJourneys)
	journeyAndGoalsRoutes.HandleFunc("GET /journeys/active", JourneyAndGoalsControllerInstance.GetActiveJourney)
	journeyAndGoalsRoutes.HandleFunc("POST /journeys/active/log", JourneyAndGoalsControllerInstance.LogJourney)
	journeyAndGoalsRoutes.HandleFunc("POST /journeys/{id}/stop", JourneyAndGoalsControllerInstance.StopJourney)
	journeyAndGoalsRoutes.HandleFunc("POST /journeys/{id}/complete", JourneyAndGoalsControllerInstance.CompleteJourney)
	journeyAndGoalsRoutes.HandleFunc("DELETE /journeys/{id}", JourneyAndGoalsControllerInstance.DeleteJourney)
	return journeyAndGoalsRoutes
}
