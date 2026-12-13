package httpadapter

import (
	"encoding/json"
	"net/http"

	"pi-dashboard/internal/application/usecase"
)

type healthResponse struct {
	Status string `json:"status"`
}

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	result := usecase.CheckHealth()
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(healthResponse{Status: result.Status}); err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}
