package userphysicalprofile

import "net/http"

var userPhysicalProfileRoutes = http.NewServeMux()

// GetUserPhysicalProfileRoutes registers the feature's routes on its controller instance.
func GetUserPhysicalProfileRoutes() *http.ServeMux {
	userPhysicalProfileRoutes.HandleFunc("POST /physical-profiles", UserPhysicalProfileControllerInstance.CreatePhysicalProfile)
	userPhysicalProfileRoutes.HandleFunc("GET /physical-profiles", UserPhysicalProfileControllerInstance.ListPhysicalProfiles)
	userPhysicalProfileRoutes.HandleFunc("GET /physical-profiles/active", UserPhysicalProfileControllerInstance.GetActivePhysicalProfile)
	userPhysicalProfileRoutes.HandleFunc("GET /physical-profiles/on/{date}", UserPhysicalProfileControllerInstance.GetPhysicalProfileOn)
	return userPhysicalProfileRoutes
}
