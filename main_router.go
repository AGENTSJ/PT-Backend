package main

import (
	"net/http"

	"pt/core/httpx"
	"pt/features/activity"
	"pt/features/advices"
	apphealth "pt/features/app_health"
	"pt/features/datasync"
	journeyandgoals "pt/features/journey_and_goals"
	"pt/features/nutrition"
	routinesandsessions "pt/features/routines_and_sessions"
	"pt/features/user"
	userphysicalprofile "pt/features/user_physical_profile"
	"pt/features/workouts"
)

var mainRouter = http.NewServeMux()

// GetMainRoutes mounts one router per top-level path. Each router gets its
// requests with the prefix stripped and handles everything under it.
func GetMainRoutes() *http.ServeMux {
	httpx.Mount(mainRouter, "/health", apphealth.GetAppHealthRoutes())
	// The user router guards each route itself: registration needs a token but
	// no registered user.
	httpx.Mount(mainRouter, "/user", user.GetUserRoutes())

	httpx.Mount(mainRouter, "/nutrition", user.Authenticate(nutrition.GetNutritionRoutes()))
	httpx.Mount(mainRouter, "/user-physical-profile", user.Authenticate(userphysicalprofile.GetUserPhysicalProfileRoutes()))
	httpx.Mount(mainRouter, "/journey-and-goals", user.Authenticate(journeyandgoals.GetJourneyAndGoalsRoutes()))
	httpx.Mount(mainRouter, "/activity", user.Authenticate(activity.GetActivityRoutes()))
	httpx.Mount(mainRouter, "/workouts", user.Authenticate(workouts.GetWorkoutsRoutes()))
	httpx.Mount(mainRouter, "/sets", user.Authenticate(workouts.GetSetsRoutes()))
	httpx.Mount(mainRouter, "/fatigue", user.Authenticate(workouts.GetFatigueRoutes()))
	httpx.Mount(mainRouter, "/routines", user.Authenticate(routinesandsessions.GetRoutinesRoutes()))
	httpx.Mount(mainRouter, "/sessions", user.Authenticate(routinesandsessions.GetSessionsRoutes()))
	httpx.Mount(mainRouter, "/advices", user.Authenticate(advices.GetAdvicesRoutes()))
	httpx.Mount(mainRouter, "/datasync", user.Authenticate(datasync.GetDatasyncRoutes()))
	return mainRouter
}
