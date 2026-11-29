package advices

import "net/http"

var advicesRoutes = http.NewServeMux()

// GetAdvicesRoutes registers the feature's routes on its controller instance.
func GetAdvicesRoutes() *http.ServeMux {
	advicesRoutes.HandleFunc("POST /advices", AdvicesControllerInstance.CreateAdvice)
	advicesRoutes.HandleFunc("GET /advices", AdvicesControllerInstance.ListAdvices)
	advicesRoutes.HandleFunc("PUT /advices/{id}/status", AdvicesControllerInstance.UpdateAdviceStatus)
	advicesRoutes.HandleFunc("DELETE /advices/{id}", AdvicesControllerInstance.DeleteAdvice)
	return advicesRoutes
}
