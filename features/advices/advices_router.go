package advices

import "net/http"

var advicesRoutes = http.NewServeMux()

// GetAdvicesRoutes serves /advices (mounted at "/advices").
func GetAdvicesRoutes() *http.ServeMux {
	advicesRoutes.HandleFunc("POST /{$}", AdvicesControllerInstance.CreateAdvice)
	advicesRoutes.HandleFunc("GET /{$}", AdvicesControllerInstance.ListAdvices)
	advicesRoutes.HandleFunc("PUT /{id}/status", AdvicesControllerInstance.UpdateAdviceStatus)
	advicesRoutes.HandleFunc("DELETE /{id}", AdvicesControllerInstance.DeleteAdvice)
	return advicesRoutes
}
