package userphysicalprofile

import "net/http"

var userPhysicalProfileRoutes = http.NewServeMux()

// GetUserPhysicalProfileRoutes wires the user physical profile feature's repository, service,
// controller and routes.
func GetUserPhysicalProfileRoutes() *http.ServeMux {
	userPhysicalProfileController := NewUserPhysicalProfileController(NewUserPhysicalProfileService(NewUserPhysicalProfileRepository()))

	userPhysicalProfileRoutes.HandleFunc("POST /physical-profiles", userPhysicalProfileController.CreatePhysicalProfile)
	userPhysicalProfileRoutes.HandleFunc("GET /physical-profiles", userPhysicalProfileController.ListPhysicalProfiles)
	userPhysicalProfileRoutes.HandleFunc("GET /physical-profiles/active", userPhysicalProfileController.GetActivePhysicalProfile)
	userPhysicalProfileRoutes.HandleFunc("GET /physical-profiles/on/{date}", userPhysicalProfileController.GetPhysicalProfileOn)
	return userPhysicalProfileRoutes
}
