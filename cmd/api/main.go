package main

import (
	"log"
	"net/http"
	"os"
	"time"

	dockeradapter "pi-dashboard/internal/adapters/docker"
	httpadapter "pi-dashboard/internal/adapters/http"
	"pi-dashboard/internal/adapters/systemmetrics"
	"pi-dashboard/internal/application/usecase"

	mobyclient "github.com/moby/moby/client"
)

func main() {
	dockerClient, err := mobyclient.New(mobyclient.FromEnv)
	if err != nil {
		log.Fatalf("create Docker client: %v", err)
	}
	defer dockerClient.Close()

	containerReader := dockeradapter.NewContainerReader(dockerClient)
	listContainers := usecase.NewListContainers(containerReader)
	hostMetricsReader := systemmetrics.NewReader()
	getHostMetrics := usecase.NewGetHostMetrics(hostMetricsReader)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	staticDir := os.Getenv("STATIC_DIR")
	if staticDir == "" {
		staticDir = "web/dist"
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           httpadapter.NewRouter(listContainers, getHostMetrics, staticDir),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("API listening on http://localhost:%s", port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("API server failed: %v", err)
	}
}
