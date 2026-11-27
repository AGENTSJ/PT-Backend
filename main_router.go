package main

import (
	"net/http"
	apphealth "pt/features/app_health"
	"pt/features/nutrition"
	"pt/features/user"
)

var mainRouter = http.NewServeMux()

func GetMainRoutes() *http.ServeMux {
	mainRouter.Handle("/", apphealth.GetAppHealthRouter())
	mainRouter.Handle("/user/", http.StripPrefix("/user", user.GetUserRoutes()))
	mainRouter.Handle("/nutrition/", user.Authenticate(http.StripPrefix("/nutrition", nutrition.GetNutritionRoutes())))
	return mainRouter
}
