package systemmetrics

import (
	"context"
	"os"
	"runtime"
	"strings"
	"time"

	"pi-dashboard/internal/application/ports"
	domainhost "pi-dashboard/internal/domain/host"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/load"
	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/sensors"
)

type Reader struct{}

func NewReader() *Reader {
	return &Reader{}
}

var _ ports.HostMetricsReader = (*Reader)(nil)

func (reader *Reader) Read(ctx context.Context) (domainhost.Metrics, error) {
	cpuUsage, err := cpu.PercentWithContext(ctx, 250*time.Millisecond, false)
	if err != nil {
		return domainhost.Metrics{}, err
	}

	memory, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return domainhost.Metrics{}, err
	}

	diskUsage, err := disk.UsageWithContext(ctx, systemDiskPath())
	if err != nil {
		return domainhost.Metrics{}, err
	}

	metrics := domainhost.Metrics{
		CPUPercent:    firstValue(cpuUsage),
		MemoryUsed:    memory.Used,
		MemoryTotal:   memory.Total,
		MemoryPercent: memory.UsedPercent,
		DiskUsed:      diskUsage.Used,
		DiskTotal:     diskUsage.Total,
		DiskPercent:   diskUsage.UsedPercent,
	}

	if info, err := host.InfoWithContext(ctx); err == nil {
		metrics.Hostname = info.Hostname
		metrics.Platform = info.Platform
	}
	if uptime, err := host.UptimeWithContext(ctx); err == nil {
		metrics.UptimeSeconds = uptime
	}
	if average, err := load.AvgWithContext(ctx); err == nil {
		metrics.LoadAverage = &domainhost.LoadAverage{
			OneMinute:      average.Load1,
			FiveMinutes:    average.Load5,
			FifteenMinutes: average.Load15,
		}
	}
	if temperature := readTemperature(ctx); temperature != nil {
		metrics.TemperatureC = temperature
	}

	return metrics, nil
}

func systemDiskPath() string {
	if root := strings.TrimSpace(os.Getenv("HOST_ROOT")); root != "" {
		if root != "/" {
			return strings.TrimRight(root, `/\`)
		}
		return root
	}

	if runtime.GOOS != "windows" {
		return "/"
	}

	if drive := os.Getenv("SystemDrive"); drive != "" {
		return drive + `\`
	}
	return `C:\`
}

func firstValue(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	return values[0]
}

func readTemperature(ctx context.Context) *float64 {
	readings, err := sensors.TemperaturesWithContext(ctx)
	if err != nil || len(readings) == 0 {
		return nil
	}

	for _, reading := range readings {
		name := strings.ToLower(reading.SensorKey)
		if strings.Contains(name, "cpu") || strings.Contains(name, "soc") || strings.Contains(name, "thermal") {
			temperature := reading.Temperature
			return &temperature
		}
	}

	temperature := readings[0].Temperature
	return &temperature
}
