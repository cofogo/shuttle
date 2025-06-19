package push_test

import (
	"context"
	"errors"
	"testing"

	"github.com/cofogo/shuttle/internal/engine"
	"github.com/cofogo/shuttle/internal/push"
)

type testItem struct{ id string }

func (t testItem) ID() string { return t.id }

type mockProvider struct{}

func (p *mockProvider) GetResources(ctx context.Context, item engine.WorkItem) ([]string, error) {
	return []string{"data"}, nil
}

type mockProcessor struct{ called *bool }

func (p *mockProcessor) ProcessResource(ctx context.Context, r string) error {
	*p.called = true
	return nil
}

type mockStateHandler struct{}

func (s *mockStateHandler) OnWorkItemStart(ctx context.Context, item engine.WorkItem) error {
	return nil
}

func (s *mockStateHandler) OnWorkItemComplete(ctx context.Context, item engine.WorkItem) error {
	return nil
}
func (s *mockStateHandler) OnWorkItemFailed(ctx context.Context, item engine.WorkItem, err error) {}

func TestPusher_Process(t *testing.T) {
	called := false
	pusher := push.NewPusher(&mockProvider{}, &mockProcessor{called: &called}, &mockStateHandler{})
	err := pusher.Process(context.Background(), testItem{id: "1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !called {
		t.Errorf("expected processor to be called")
	}
}

type failStateHandler struct{}

func (s *failStateHandler) OnWorkItemStart(ctx context.Context, item engine.WorkItem) error {
	return errors.New("start denied")
}

func (s *failStateHandler) OnWorkItemComplete(ctx context.Context, item engine.WorkItem) error {
	return nil
}
func (s *failStateHandler) OnWorkItemFailed(ctx context.Context, item engine.WorkItem, err error) {}

func TestPusher_StateHandlerBlocksStart(t *testing.T) {
	called := false
	pusher := push.NewPusher(&mockProvider{}, &mockProcessor{called: &called}, &failStateHandler{})
	err := pusher.Process(context.Background(), testItem{id: "blocked"})
	if err == nil {
		t.Error("expected failure from state handler start")
	}
}
