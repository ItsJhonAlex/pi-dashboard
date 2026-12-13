package ports

import (
	"context"

	domaincontainer "pi-dashboard/internal/domain/container"
)

type ContainerReader interface {
	List(ctx context.Context) ([]domaincontainer.Container, error)
}
