package httpadapter

import (
	"context"
	"log"
	"net/http"
	"time"

	"pi-dashboard/internal/application/usecase"
	domainhost "pi-dashboard/internal/domain/host"
)

type hostMetricsResponse struct {
	Hostname      string                   `json:"hostname"`
	Platform      string                   `json:"platform"`
	CPUPercent    float64                  `json:"cpuPercent"`
	MemoryUsed    uint64                   `json:"memoryUsedBytes"`
	MemoryTotal   uint64                   `json:"memoryTotalBytes"`
	MemoryPercent float64                  `json:"memoryPercent"`
	DiskUsed      uint64                   `json:"diskUsedBytes"`
	DiskTotal     uint64                   `json:"diskTotalBytes"`
	DiskPercent   float64                  `json:"diskPercent"`
	TemperatureC  *float64                 `json:"temperatureC,omitempty"`
	LoadAverage   *hostLoadAverageResponse `json:"loadAverage,omitempty"`
	UptimeSeconds uint64                   `json:"uptimeSeconds"`
}

type hostLoadAverageResponse struct {
	OneMinute      float64 `json:"oneMinute"`
	FiveMinutes    float64 `json:"fiveMinutes"`
	FifteenMinutes float64 `json:"fifteenMinutes"`
}

func hostMetricsHandler(getHostMetrics *usecase.GetHostMetrics) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		metrics, err := getHostMetrics.Execute(ctx)
		if err != nil {
			log.Printf("read host metrics: %v", err)
			writeJSON(w, http.StatusServiceUnavailable, errorResponse{
				Error: "Host metrics are unavailable",
			})
			return
		}

		writeJSON(w, http.StatusOK, toHostMetricsResponse(metrics))
	}
}

func toHostMetricsResponse(metrics domainhost.Metrics) hostMetricsResponse {
	response := hostMetricsResponse{
		Hostname:      metrics.Hostname,
		Platform:      metrics.Platform,
		CPUPercent:    metrics.CPUPercent,
		MemoryUsed:    metrics.MemoryUsed,
		MemoryTotal:   metrics.MemoryTotal,
		MemoryPercent: metrics.MemoryPercent,
		DiskUsed:      metrics.DiskUsed,
		DiskTotal:     metrics.DiskTotal,
		DiskPercent:   metrics.DiskPercent,
		TemperatureC:  metrics.TemperatureC,
		UptimeSeconds: metrics.UptimeSeconds,
	}
	if metrics.LoadAverage != nil {
		response.LoadAverage = &hostLoadAverageResponse{
			OneMinute:      metrics.LoadAverage.OneMinute,
			FiveMinutes:    metrics.LoadAverage.FiveMinutes,
			FifteenMinutes: metrics.LoadAverage.FifteenMinutes,
		}
	}
	return response
}
