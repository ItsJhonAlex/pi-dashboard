package httpadapter

import (
	"context"

	domaincontainer "pi-dashboard/internal/domain/container"
	domainhost "pi-dashboard/internal/domain/host"
)

type stubContainerReader struct{}

func (stubContainerReader) List(context.Context) ([]domaincontainer.Container, error) {
	return nil, nil
}

type stubHostMetricsReader struct{}

func (stubHostMetricsReader) Read(context.Context) (domainhost.Metrics, error) {
	return domainhost.Metrics{}, nil
}
