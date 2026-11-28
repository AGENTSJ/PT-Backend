package main

import (
	"net/http"
	"pt/features/activity"
	apphealth "pt/features/app_health"
	journeyandgoals "pt/features/journey_and_goals"
	"pt/features/nutrition"
	"pt/features/user"
	"pt/features/user_physical_profile"
)

var mainRouter = http.NewServeMux()

func GetMainRoutes() *http.ServeMux {
	mainRouter.Handle("/", apphealth.GetAppHealthRouter())
	mainRouter.Handle("/user/", http.StripPrefix("/user", user.GetUserRoutes()))
	mainRouter.Handle("/nutrition/", user.Authenticate(http.StripPrefix("/nutrition", nutrition.GetNutritionRoutes())))
	mainRouter.Handle("/user-physical-profile/", user.Authenticate(http.StripPrefix("/user-physical-profile", userphysicalprofile.GetUserPhysicalProfileRoutes())))
	mainRouter.Handle("/journey-and-goals/", user.Authenticate(http.StripPrefix("/journey-and-goals", journeyandgoals.GetJourneyAndGoalsRoutes())))
	mainRouter.Handle("/activity/", user.Authenticate(http.StripPrefix("/activity", activity.GetActivityRoutes())))
	return mainRouter
}
