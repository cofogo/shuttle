// shuttle/internal/engine/processor.go
package engine

import (
	"context"
	"fmt"
	"log"
	"os"
	"sync"
)

// Processor is a generic Action that processes work items concurrently.
type Processor struct {
	JobProvider   JobProvider   // you’ll need to import or alias this
	ItemProcessor ItemProcessor // or expose it via your shim
	Concurrency   int
	Logger        *log.Logger
}

// NewProcessor constructs a Processor as an engine.Action.
// If you want to keep returning engine.Action directly:
func NewProcessor(jp JobProvider, ip ItemProcessor, concurrency int) Action {
	return &Processor{
		JobProvider:   jp,
		ItemProcessor: ip,
		Concurrency:   concurrency,
		Logger:        log.New(os.Stdout, "[ProcessorAction] ", log.LstdFlags),
	}
}

// Run delegates to ItemProcessor for each WorkItem, up to Concurrency.
func (p *Processor) Run(ctx context.Context) error {
	p.Logger.Println("Executing Processor action...")
	items, err := p.JobProvider.GetPendingJobs(ctx)
	if err != nil {
		return fmt.Errorf("processor action failed to get work items: %w", err)
	}
	if len(items) == 0 {
		p.Logger.Println("No work items to process.")
		return nil
	}
	p.Logger.Printf("Found %d work items to process.", len(items))

	var wg sync.WaitGroup
	sem := make(chan struct{}, p.Concurrency)
	errCh := make(chan error, len(items))

	for _, wi := range items {
		wg.Add(1)
		sem <- struct{}{}
		go func(item WorkItem) {
			defer wg.Done()
			defer func() { <-sem }()
			if err := p.ItemProcessor.Process(ctx, item); err != nil {
				p.Logger.Printf("ERROR processing item %s: %v", item.ID(), err)
				errCh <- err
			}
		}(wi)
	}

	wg.Wait()
	close(errCh)
	if len(errCh) > 0 {
		return fmt.Errorf("processor action finished with %d errors", len(errCh))
	}
	return nil
}
