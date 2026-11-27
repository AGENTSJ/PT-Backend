package main

import (
	"net/http"
	apphealth "pt/features/app_health"
	"pt/features/food"
)

var mainRouter = http.NewServeMux()

func GetMainRoutes() *http.ServeMux {
	mainRouter.Handle("/", apphealth.GetAppHealthRouter())
	mainRouter.Handle("/food/", http.StripPrefix("/food", food.GetFoodRoutes()))
	return mainRouter
}
