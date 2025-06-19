package engine_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/cofogo/shuttle/internal/engine"
)

type mockItem struct{ id string }

func (m mockItem) ID() string { return m.id }

type mockJobProvider struct{}

func (p *mockJobProvider) GetPendingJobs(ctx context.Context) ([]engine.WorkItem, error) {
	return []engine.WorkItem{mockItem{"1"}, mockItem{"2"}}, nil
}

type countingProcessor struct {
	count *int32
	fail  bool
}

func (p *countingProcessor) Process(ctx context.Context, item engine.WorkItem) error {
	atomic.AddInt32(p.count, 1)
	if p.fail {
		return errors.New("fail")
	}
	return nil
}

func TestProcessor_Success(t *testing.T) {
	var count int32
	proc := engine.NewProcessor(
		&mockJobProvider{},
		&countingProcessor{count: &count},
		2,
	)

	if err := proc.Run(context.Background()); err != nil {
		t.Errorf("expected success, got error: %v", err)
	}
	if count != 2 {
		t.Errorf("expected 2 items to be processed, got %d", count)
	}
}

func TestProcessor_Failure(t *testing.T) {
	var count int32
	proc := engine.NewProcessor(
		&mockJobProvider{},
		&countingProcessor{count: &count, fail: true},
		2,
	)

	err := proc.Run(context.Background())
	if err == nil {
		t.Errorf("expected error, got nil")
	}
}
