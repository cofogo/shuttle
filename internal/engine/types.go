package engine

import "context"

// Action is the interface that performs a single unit of work.
type Action interface {
	Run(ctx context.Context) error
}

// Job defines a unit of work within a workflow, including its dependencies.
type Job struct {
	Name      string   // unique
	DependsOn []string // must finish before this one runs
	Action    Action   // work to perform
}

// WorkItem represents a generic unit of work with an identifier.
type WorkItem interface {
	ID() string
}

// JobProvider retrieves pending WorkItems for processing.
type JobProvider interface {
	GetPendingJobs(ctx context.Context) ([]WorkItem, error)
}

// ItemProcessor defines logic to process a single WorkItem.
type ItemProcessor interface {
	Process(ctx context.Context, item WorkItem) error
}
