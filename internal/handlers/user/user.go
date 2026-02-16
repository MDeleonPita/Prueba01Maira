package user

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/z-repos/template-api-go/internal/services/collector"
)

type HTTPHandler struct {
	collectorService collector.ICollectorService
}

func NewHTTPHandler(collectorService collector.ICollectorService) *HTTPHandler {
	return &HTTPHandler{collectorService}
}

func (h *HTTPHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)

	// Ejecutar el servicio pasando el contexto de la request
	response, err := h.collectorService.GetUser(r.Context(), vars["id"])

	// Manejar la respuesta
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}
