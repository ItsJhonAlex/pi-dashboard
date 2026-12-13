package usecase

import (
	"context"

	"pi-dashboard/internal/application/ports"
	domaincontainer "pi-dashboard/internal/domain/container"
)

type ListContainers struct {
	reader ports.ContainerReader
}

func NewListContainers(reader ports.ContainerReader) *ListContainers {
	return &ListContainers{reader: reader}
}

func (uc *ListContainers) Execute(
	ctx context.Context,
) ([]domaincontainer.Container, error) {
	return uc.reader.List(ctx)
}
