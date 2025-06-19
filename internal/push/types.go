package push

import (
	"context"

	"github.com/cofogo/shuttle/internal/engine"
)

type ResourceProvider[T any] interface {
	GetResources(ctx context.Context, item engine.WorkItem) ([]T, error)
}

type ResourceProcessor[T any] interface {
	ProcessResource(ctx context.Context, resource T) error
}

type ItemProcessor interface {
	Process(ctx context.Context, item engine.WorkItem) error
}

type StateHandler interface {
	OnWorkItemStart(ctx context.Context, item engine.WorkItem) error
	OnWorkItemComplete(ctx context.Context, item engine.WorkItem) error
	OnWorkItemFailed(ctx context.Context, item engine.WorkItem, err error)
}
