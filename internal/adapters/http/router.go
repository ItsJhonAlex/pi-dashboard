package httpadapter

import (
	"net/http"

	"pi-dashboard/internal/application/usecase"
)

func NewRouter(
	listContainers *usecase.ListContainers,
	getHostMetrics *usecase.GetHostMetrics,
	staticDir string,
) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", healthHandler)
	mux.HandleFunc("GET /api/version", versionHandler)
	mux.HandleFunc("GET /api/containers", containersHandler(listContainers))
	mux.HandleFunc("GET /api/host/metrics", hostMetricsHandler(getHostMetrics))
	mux.Handle("/", spaFileServer(staticDir))
	return mux
}
