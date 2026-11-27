package nutrition

import "net/http"

var nutritionRoutes = http.NewServeMux()

// GetNutritionRoutes wires the nutrition feature's repository, service,
// controller and routes.
func GetNutritionRoutes() *http.ServeMux {
	nutritionController := NewNutritionController(NewNutritionService(NewNutritionRepository()))

	nutritionRoutes.HandleFunc("POST /foods", nutritionController.CreateFood)
	nutritionRoutes.HandleFunc("GET /foods", nutritionController.ListFoods)
	nutritionRoutes.HandleFunc("GET /foods/{id}", nutritionController.GetFood)
	nutritionRoutes.HandleFunc("DELETE /foods/{id}", nutritionController.DeleteFood)

	nutritionRoutes.HandleFunc("GET /days", nutritionController.ListDays)
	nutritionRoutes.HandleFunc("GET /days/{date}", nutritionController.GetDay)
	nutritionRoutes.HandleFunc("GET /days/{date}/meals/{mealCode}/suggestions", nutritionController.SuggestFoods)
	nutritionRoutes.HandleFunc("POST /days/{date}/meals/{mealCode}/logged-foods", nutritionController.AddLoggedFood)

	nutritionRoutes.HandleFunc("PUT /logged-foods/{id}", nutritionController.UpdateLoggedFood)
	nutritionRoutes.HandleFunc("DELETE /logged-foods/{id}", nutritionController.DeleteLoggedFood)
	return nutritionRoutes
}
