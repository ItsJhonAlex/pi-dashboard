package httpadapter

import (
	"encoding/json"
	"net/http"

	"pi-dashboard/internal/buildinfo"
)

type versionResponse struct {
	Version string `json:"version"`
}

func versionHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(versionResponse{
		Version: buildinfo.Current(),
	}); err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}