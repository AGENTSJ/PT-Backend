package nutrition

import "net/http"

var nutritionRoutes = http.NewServeMux()

// GetNutritionRoutes registers the feature's routes on its controller instance.
func GetNutritionRoutes() *http.ServeMux {
	nutritionRoutes.HandleFunc("POST /foods", NutritionControllerInstance.CreateFood)
	nutritionRoutes.HandleFunc("GET /foods", NutritionControllerInstance.ListFoods)
	nutritionRoutes.HandleFunc("GET /foods/{id}", NutritionControllerInstance.GetFood)
	nutritionRoutes.HandleFunc("DELETE /foods/{id}", NutritionControllerInstance.DeleteFood)

	nutritionRoutes.HandleFunc("GET /days", NutritionControllerInstance.ListDays)
	nutritionRoutes.HandleFunc("GET /days/{date}", NutritionControllerInstance.GetDay)
	nutritionRoutes.HandleFunc("GET /days/{date}/meals/{mealCode}/suggestions", NutritionControllerInstance.SuggestFoods)
	nutritionRoutes.HandleFunc("POST /days/{date}/meals/{mealCode}/logged-foods", NutritionControllerInstance.AddLoggedFood)

	nutritionRoutes.HandleFunc("PUT /logged-foods/{id}", NutritionControllerInstance.UpdateLoggedFood)
	nutritionRoutes.HandleFunc("DELETE /logged-foods/{id}", NutritionControllerInstance.DeleteLoggedFood)
	return nutritionRoutes
}
