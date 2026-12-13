package ports

import (
	"context"

	domainhost "pi-dashboard/internal/domain/host"
)

type HostMetricsReader interface {
	Read(ctx context.Context) (domainhost.Metrics, error)
}
