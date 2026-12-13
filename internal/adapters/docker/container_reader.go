package dockeradapter

import (
	"context"
	"encoding/json"
	"io"
	"strings"
	"sync"

	"pi-dashboard/internal/application/ports"
	domaincontainer "pi-dashboard/internal/domain/container"

	containertypes "github.com/moby/moby/api/types/container"
	mobyclient "github.com/moby/moby/client"
)

type dockerAPI interface {
	ContainerList(
		ctx context.Context,
		options mobyclient.ContainerListOptions,
	) (mobyclient.ContainerListResult, error)
	ContainerStats(
		ctx context.Context,
		containerID string,
		options mobyclient.ContainerStatsOptions,
	) (mobyclient.ContainerStatsResult, error)
}

type ContainerReader struct {
	client dockerAPI
}

func NewContainerReader(client dockerAPI) *ContainerReader {
	return &ContainerReader{client: client}
}

var _ ports.ContainerReader = (*ContainerReader)(nil)

func (reader *ContainerReader) List(
	ctx context.Context,
) ([]domaincontainer.Container, error) {
	result, err := reader.client.ContainerList(
		ctx,
		mobyclient.ContainerListOptions{All: true},
	)
	if err != nil {
		return nil, err
	}

	containers := make([]domaincontainer.Container, 0, len(result.Items))

	for _, item := range result.Items {
		name := item.ID
		if len(item.Names) > 0 {
			name = strings.TrimPrefix(item.Names[0], "/")
		}

		ports := make([]domaincontainer.PublishedPort, 0, len(item.Ports))
		for _, port := range item.Ports {
			ports = append(ports, domaincontainer.PublishedPort{
				PrivatePort: port.PrivatePort,
				PublicPort:  port.PublicPort,
				Type:        port.Type,
			})
		}

		containers = append(containers, domaincontainer.Container{
			ID:     item.ID,
			Name:   name,
			Image:  item.Image,
			State:  string(item.State),
			Status: item.Status,
			Ports:  ports,
		})
	}

	var workers sync.WaitGroup
	semaphore := make(chan struct{}, 4)

	for index := range containers {
		if containers[index].State != "running" {
			continue
		}

		workers.Add(1)
		semaphore <- struct{}{}
		go func(index int, id string) {
			defer workers.Done()
			defer func() { <-semaphore }()

			usage, err := reader.readResourceUsage(ctx, id)
			if err == nil {
				containers[index].Resources = usage
			}
		}(index, containers[index].ID)
	}

	workers.Wait()
	return containers, nil
}

func (reader *ContainerReader) readResourceUsage(
	ctx context.Context,
	containerID string,
) (*domaincontainer.ResourceUsage, error) {
	result, err := reader.client.ContainerStats(ctx, containerID, mobyclient.ContainerStatsOptions{
		Stream:                false,
		IncludePreviousSample: true,
	})
	if err != nil {
		return nil, err
	}
	defer result.Body.Close()

	var stats containertypes.StatsResponse
	if err := json.NewDecoder(io.LimitReader(result.Body, 1<<20)).Decode(&stats); err != nil {
		return nil, err
	}

	memoryUsage := stats.MemoryStats.Usage
	if inactiveFile := stats.MemoryStats.Stats["inactive_file"]; inactiveFile < memoryUsage {
		memoryUsage -= inactiveFile
	}

	usage := &domaincontainer.ResourceUsage{
		MemoryBytes:      memoryUsage,
		MemoryLimitBytes: stats.MemoryStats.Limit,
	}
	if usage.MemoryLimitBytes > 0 {
		usage.MemoryPercent = float64(usage.MemoryBytes) / float64(usage.MemoryLimitBytes) * 100
	}

	cpuCurrent := stats.CPUStats.CPUUsage.TotalUsage
	cpuPrevious := stats.PreCPUStats.CPUUsage.TotalUsage
	systemCurrent := stats.CPUStats.SystemUsage
	systemPrevious := stats.PreCPUStats.SystemUsage
	onlineCPUs := stats.CPUStats.OnlineCPUs
	if onlineCPUs == 0 {
		onlineCPUs = uint32(len(stats.CPUStats.CPUUsage.PercpuUsage))
	}
	if cpuCurrent >= cpuPrevious && systemCurrent > systemPrevious && onlineCPUs > 0 {
		cpuDelta := cpuCurrent - cpuPrevious
		systemDelta := systemCurrent - systemPrevious
		usage.CPUPercent = float64(cpuDelta) / float64(systemDelta) * float64(onlineCPUs) * 100
	}

	return usage, nil
}
