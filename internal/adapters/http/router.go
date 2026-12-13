package httpadapter

import (
	"net/http"

	"pi-dashboard/internal/application/usecase"
)

func NewRouter(
	listContainers *usecase.ListContainers,
	getHostMetrics *usecase.GetHostMetrics,
) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", healthHandler)
	mux.HandleFunc("GET /api/containers", containersHandler(listContainers))
	mux.HandleFunc("GET /api/host/metrics", hostMetricsHandler(getHostMetrics))
	return mux
}
