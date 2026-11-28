package advices

import "net/http"

var advicesRoutes = http.NewServeMux()

// GetAdvicesRoutes wires the advices feature's repository, service,
// controller and routes. Paths are full (mounted without a prefix).
func GetAdvicesRoutes() *http.ServeMux {
	advicesController := NewAdvicesController(NewAdvicesService(NewAdvicesRepository()))

	advicesRoutes.HandleFunc("POST /advices", advicesController.CreateAdvice)
	advicesRoutes.HandleFunc("GET /advices", advicesController.ListAdvices)
	advicesRoutes.HandleFunc("PUT /advices/{id}/status", advicesController.UpdateAdviceStatus)
	advicesRoutes.HandleFunc("DELETE /advices/{id}", advicesController.DeleteAdvice)
	return advicesRoutes
}
