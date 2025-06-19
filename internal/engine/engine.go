package engine

import (
	"log"
	"os"
)

// Engine orchestrates a workflow of jobs with dependencies.
type Engine struct {
	Concurrency int
	logger      *log.Logger
}

// NewEngine creates a new workflow engine.
func NewEngine() *Engine {
	return &Engine{
		Concurrency: 4,
		logger:      log.New(os.Stdout, "[ShuttleEngine] ", log.LstdFlags),
	}
}
