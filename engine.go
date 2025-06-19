package shuttle

import "github.com/cofogo/cofogo-cli/internal/shuttle/internal/engine"

// Engine is the workflow engine orchestration type.
// Alias to engine.Engine to expose it at the module root.
type Engine = engine.Engine

// Action is the interface for work units, re-exported from engine.
type Action = engine.Action

// Job represents a unit of work with dependencies, re-exported from engine.
type Job = engine.Job

type WorkItem = engine.WorkItem

// NewEngine creates a new workflow engine with default settings.
var NewEngine = engine.NewEngine

// NewProcessor constructs a generic Processor action.
var NewProcessor = engine.NewProcessor
