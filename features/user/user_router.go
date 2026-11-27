package user

import "net/http"

var userRoutes = http.NewServeMux()

// GetUserRoutes wires the user feature's repository, service, controller and routes.
func GetUserRoutes() *http.ServeMux {
	userController := NewUserController(NewUserService(NewUserRepository()))

	userRoutes.HandleFunc("POST /users", userController.Create)
	userRoutes.HandleFunc("GET /users/{id}", userController.Get)
	return userRoutes
}
