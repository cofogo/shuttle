package push

import (
	"context"

	"github.com/cofogo/cofogo-cli/internal/shuttle/internal/engine"
)

type Resource[T any] struct {
	Data T
}

type ResourceProvider[T any] interface {
	GetResources(ctx context.Context, item engine.WorkItem) ([]Resource[T], error)
}

type ResourceProcessor[T any] interface {
	ProcessResource(ctx context.Context, resource Resource[T]) error
}

type ItemProcessor interface {
	Process(ctx context.Context, item engine.WorkItem) error
}

type StateHandler interface {
	OnWorkItemStart(ctx context.Context, item engine.WorkItem) error
	OnWorkItemComplete(ctx context.Context, item engine.WorkItem) error
	OnWorkItemFailed(ctx context.Context, item engine.WorkItem, err error)
}
