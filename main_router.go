package main

import (
	"net/http"
	"pt/features/activity"
	"pt/features/advices"
	apphealth "pt/features/app_health"
	journeyandgoals "pt/features/journey_and_goals"
	"pt/features/nutrition"
	routinesandsessions "pt/features/routines_and_sessions"
	"pt/features/user"
	userphysicalprofile "pt/features/user_physical_profile"
	"pt/features/workouts"
)

var mainRouter = http.NewServeMux()

func GetMainRoutes() *http.ServeMux {
	mainRouter.Handle("/", apphealth.GetAppHealthRouter())
	// The signed-in user's own routes.
	mainRouter.Handle("/user/me", user.Authenticate(http.StripPrefix("/user", user.GetUserMeRoutes())))
	// More specific than "/user/me" (it names a method): registration needs a
	// valid token but no registered user.
	mainRouter.Handle("POST /user/me", user.RequireToken(http.StripPrefix("/user", user.GetUserRegisterRoutes())))
	mainRouter.Handle("/nutrition/", user.Authenticate(http.StripPrefix("/nutrition", nutrition.GetNutritionRoutes())))
	mainRouter.Handle("/user-physical-profile/", user.Authenticate(http.StripPrefix("/user-physical-profile", userphysicalprofile.GetUserPhysicalProfileRoutes())))
	mainRouter.Handle("/journey-and-goals/", user.Authenticate(http.StripPrefix("/journey-and-goals", journeyandgoals.GetJourneyAndGoalsRoutes())))
	mainRouter.Handle("/activity/", user.Authenticate(http.StripPrefix("/activity", activity.GetActivityRoutes())))

	// These features own top-level paths, so they are mounted without a prefix.
	// Each is registered at "/x" and "/x/": with only "/x/", a POST /x would be
	// redirected.
	workoutsHandler := user.Authenticate(workouts.GetWorkoutsRoutes())
	mainRouter.Handle("/workouts", workoutsHandler)
	mainRouter.Handle("/workouts/", workoutsHandler)
	mainRouter.Handle("/sets", workoutsHandler)
	mainRouter.Handle("/sets/", workoutsHandler)
	mainRouter.Handle("/fatigue", workoutsHandler)
	routinesAndSessionsHandler := user.Authenticate(routinesandsessions.GetRoutinesAndSessionsRoutes())
	mainRouter.Handle("/routines", routinesAndSessionsHandler)
	mainRouter.Handle("/routines/", routinesAndSessionsHandler)
	mainRouter.Handle("/sessions", routinesAndSessionsHandler)
	mainRouter.Handle("/sessions/", routinesAndSessionsHandler)
	advicesHandler := user.Authenticate(advices.GetAdvicesRoutes())
	mainRouter.Handle("/advices", advicesHandler)
	mainRouter.Handle("/advices/", advicesHandler)
	return mainRouter
}
