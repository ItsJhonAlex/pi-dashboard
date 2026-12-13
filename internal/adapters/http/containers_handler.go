package httpadapter

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"pi-dashboard/internal/application/usecase"
	domaincontainer "pi-dashboard/internal/domain/container"
)

type containerPortResponse struct {
	PrivatePort uint16 `json:"privatePort"`
	PublicPort  uint16 `json:"publicPort"`
	Type        string `json:"type"`
}

type containerResponse struct {
	ID        string                  `json:"id"`
	Name      string                  `json:"name"`
	Image     string                  `json:"image"`
	State     string                  `json:"state"`
	Status    string                  `json:"status"`
	Ports     []containerPortResponse `json:"ports"`
	Resources *resourceUsageResponse  `json:"resources,omitempty"`
}

type resourceUsageResponse struct {
	CPUPercent       float64 `json:"cpuPercent"`
	MemoryBytes      uint64  `json:"memoryBytes"`
	MemoryLimitBytes uint64  `json:"memoryLimitBytes"`
	MemoryPercent    float64 `json:"memoryPercent"`
}

type containersResponse struct {
	Items []containerResponse `json:"items"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func containersHandler(listContainers *usecase.ListContainers) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
		defer cancel()

		containers, err := listContainers.Execute(ctx)
		if err != nil {
			log.Printf("list containers: %v", err)
			writeJSON(w, http.StatusServiceUnavailable, errorResponse{
				Error: "Docker is unavailable",
			})
			return
		}

		items := make([]containerResponse, 0, len(containers))
		for _, item := range containers {
			items = append(items, toContainerResponse(item))
		}

		writeJSON(w, http.StatusOK, containersResponse{Items: items})
	}
}

func toContainerResponse(
	item domaincontainer.Container,
) containerResponse {
	ports := make([]containerPortResponse, 0, len(item.Ports))
	for _, port := range item.Ports {
		ports = append(ports, containerPortResponse{
			PrivatePort: port.PrivatePort,
			PublicPort:  port.PublicPort,
			Type:        port.Type,
		})
	}

	response := containerResponse{
		ID:     item.ID,
		Name:   item.Name,
		Image:  item.Image,
		State:  item.State,
		Status: item.Status,
		Ports:  ports,
	}
	if item.Resources != nil {
		response.Resources = &resourceUsageResponse{
			CPUPercent:       item.Resources.CPUPercent,
			MemoryBytes:      item.Resources.MemoryBytes,
			MemoryLimitBytes: item.Resources.MemoryLimitBytes,
			MemoryPercent:    item.Resources.MemoryPercent,
		}
	}
	return response
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("write JSON response: %v", err)
	}
}
