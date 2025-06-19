package engine_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cofogo/shuttle/internal/engine"
)

type actionFunc func(ctx context.Context) error

func (f actionFunc) Run(ctx context.Context) error {
	return f(ctx)
}

func testLogger() *log.Logger {
	return log.New(io.Discard, "", 0)
}

func TestEngine_RunSingleJob(t *testing.T) {
	called := false
	job := engine.Job{
		Name: "job1",
		Action: actionFunc(func(ctx context.Context) error {
			called = true
			return nil
		}),
	}

	err := engine.NewEngine().Run(context.Background(), []engine.Job{job})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !called {
		t.Error("expected job to be executed")
	}
}

func TestEngine_RunWithDependencies(t *testing.T) {
	var mu sync.Mutex
	var order []string

	jobA := engine.Job{
		Name: "A",
		Action: actionFunc(func(ctx context.Context) error {
			mu.Lock()
			order = append(order, "A")
			mu.Unlock()
			return nil
		}),
	}

	jobB := engine.Job{
		Name:      "B",
		DependsOn: []string{"A"},
		Action: actionFunc(func(ctx context.Context) error {
			mu.Lock()
			order = append(order, "B")
			mu.Unlock()
			return nil
		}),
	}

	err := engine.NewEngine().Run(context.Background(), []engine.Job{jobA, jobB})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(order) != 2 || order[0] != "A" || order[1] != "B" {
		t.Errorf("expected execution order A -> B, got %v", order)
	}
}

func TestEngine_RunWithFailingJob(t *testing.T) {
	job := engine.Job{
		Name: "fail-job",
		Action: actionFunc(func(ctx context.Context) error {
			return errors.New("simulated failure")
		}),
	}

	err := engine.NewEngine().Run(context.Background(), []engine.Job{job})
	if err == nil {
		t.Fatal("expected error but got nil")
	}
}

func TestEngine_RespectsMaxConcurrency(t *testing.T) {
	var (
		currentRunning int32
		maxSeen        int32
		mu             sync.Mutex
	)

	concurrency := 3
	e := engine.NewEngine()
	e.Concurrency = concurrency

	var jobs []engine.Job
	for i := 0; i < 10; i++ {
		name := fmt.Sprintf("job-%d", i)
		jobs = append(jobs, engine.Job{
			Name: name,
			Action: actionFunc(func(ctx context.Context) error {
				n := atomic.AddInt32(&currentRunning, 1)
				mu.Lock()
				if n > maxSeen {
					maxSeen = n
				}
				mu.Unlock()

				time.Sleep(20 * time.Millisecond)

				atomic.AddInt32(&currentRunning, -1)
				return nil
			}),
		})
	}

	err := e.Run(context.Background(), jobs)
	if err != nil {
		t.Fatalf("unexpected engine error: %v", err)
	}

	if maxSeen > int32(concurrency) {
		t.Errorf("expected max concurrency %d, but saw %d", concurrency, maxSeen)
	}
}
