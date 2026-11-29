package user

import "net/http"

var userRoutes = http.NewServeMux()

// GetUserRoutes serves /user (mounted at "/user"). Each route picks its own
// guard: registering needs only a valid token, since the caller has no user
// yet; the rest need a registered user.
func GetUserRoutes() *http.ServeMux {
	userRoutes.Handle("POST /me", RequireToken(http.HandlerFunc(UserControllerInstance.Register)))
	userRoutes.Handle("GET /me", Authenticate(http.HandlerFunc(UserControllerInstance.GetMe)))
	userRoutes.Handle("PUT /me", Authenticate(http.HandlerFunc(UserControllerInstance.UpdateMe)))
	return userRoutes
}
