package push

import (
	"context"
	"fmt"
	"sync"

	"github.com/cofogo/cofogo-cli/internal/shuttle/internal/engine"
)

// Pusher is now a generic struct that is type-safe.
// It holds a provider and processor that must operate on the same type T.
type Pusher[T any] struct {
	Provider     ResourceProvider[T]
	Processor    ResourceProcessor[T]
	StateHandler StateHandler
}

// NewPusher is a generic function that constructs a type-safe Pusher.
// It ensures at compile time that the provider and processor are compatible.
// It returns a non-generic ItemProcessor to hide the complexity from the engine.
func NewPusher[T any](p ResourceProvider[T], r ResourceProcessor[T], sh StateHandler) ItemProcessor {
	return &Pusher[T]{Provider: p, Processor: r, StateHandler: sh}
}

// Process executes the entire workflow for a single work item.
// The method signature matches the non-generic ItemProcessor interface.
func (p *Pusher[T]) Process(ctx context.Context, item engine.WorkItem) error {
	if err := p.StateHandler.OnWorkItemStart(ctx, item); err != nil {
		return err
	}

	resources, err := p.Provider.GetResources(ctx, item)
	if err != nil {
		p.StateHandler.OnWorkItemFailed(ctx, item, err)
		return err
	}

	if len(resources) == 0 {
		return p.StateHandler.OnWorkItemComplete(ctx, item)
	}

	var wg sync.WaitGroup
	errCh := make(chan error, len(resources))

	for _, resource := range resources {
		wg.Add(1)
		// The `r` variable is now correctly inferred as type Resource[T].
		go func(r Resource[T]) {
			defer wg.Done()
			if err := p.Processor.ProcessResource(ctx, r); err != nil {
				errCh <- fmt.Errorf("failed to process resource: %w", err)
			}
		}(resource)
	}
	wg.Wait()
	close(errCh)

	if len(errCh) > 0 {
		firstErr := <-errCh
		err := fmt.Errorf("item %s had %d processing error(s), first error: %v", item.ID(), len(errCh)+1, firstErr)
		p.StateHandler.OnWorkItemFailed(ctx, item, err)
		return err
	}

	return p.StateHandler.OnWorkItemComplete(ctx, item)
}
