package user

import "net/http"

var userMeRoutes = http.NewServeMux()

// GetUserMeRoutes serves the signed-in user's own routes. Mount it behind
// Authenticate.
func GetUserMeRoutes() *http.ServeMux {
	userController := NewUserController(NewUserService(NewUserRepository()))

	userMeRoutes.HandleFunc("GET /me", userController.GetMe)
	userMeRoutes.HandleFunc("PUT /me", userController.UpdateMe)
	return userMeRoutes
}

var userRegisterRoutes = http.NewServeMux()

// GetUserRegisterRoutes serves POST /me, which creates the signed-in Auth0
// account's user. Mount it behind RequireToken: the caller has a valid token
// but isn't registered yet, so Authenticate would reject it.
func GetUserRegisterRoutes() *http.ServeMux {
	userController := NewUserController(NewUserService(NewUserRepository()))

	userRegisterRoutes.HandleFunc("POST /me", userController.Register)
	return userRegisterRoutes
}
