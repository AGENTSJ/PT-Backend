package food

import "net/http"

// RegisterFoodRoutes wires the food feature's repository, service, controller and routes.
var foodRoutes = http.NewServeMux()

func GetFoodRoutes() *http.ServeMux {
	foodController := NewFoodController(NewFoodService(NewFoodRepository()))

	foodRoutes.HandleFunc("POST /foods", foodController.Create)
	foodRoutes.HandleFunc("GET /foods", foodController.List)
	foodRoutes.HandleFunc("GET /foods/{id}", foodController.Get)
	return foodRoutes
}
