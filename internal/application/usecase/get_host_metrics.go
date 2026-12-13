package usecase

import (
	"context"

	"pi-dashboard/internal/application/ports"
	domainhost "pi-dashboard/internal/domain/host"
)

type GetHostMetrics struct {
	reader ports.HostMetricsReader
}

func NewGetHostMetrics(reader ports.HostMetricsReader) *GetHostMetrics {
	return &GetHostMetrics{reader: reader}
}

func (uc *GetHostMetrics) Execute(ctx context.Context) (domainhost.Metrics, error) {
	return uc.reader.Read(ctx)
}
