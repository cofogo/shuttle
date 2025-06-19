package shuttle

import "github.com/cofogo/shuttle/internal/push"

// ResourceProvider[T] fetches the resources of type T for each WorkItem.
type ResourceProvider[T any] = push.ResourceProvider[T]

// ResourceProcessor[T] processes each resource of type T.
type ResourceProcessor[T any] = push.ResourceProcessor[T]

// StateHandler reacts to lifecycle events of each WorkItem.
type StateHandler = push.StateHandler

// NewPusher constructs a generic, type-safe bulk action.
// Users don’t need to import internal/push or worry about generics under the hood.
func NewPusher[T any](
	provider ResourceProvider[T],
	processor ResourceProcessor[T],
	sh StateHandler,
) push.ItemProcessor {
	return push.NewPusher(provider, processor, sh)
}
