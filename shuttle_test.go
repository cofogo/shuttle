package shuttle_test

import (
	"context"
	"testing"

	"github.com/cofogo/shuttle"
)

type testAction struct {
	called *bool
}

func (a *testAction) Run(ctx context.Context) error {
	*a.called = true
	return nil
}

func TestShuttle_Engine_Run(t *testing.T) {
	called := false
	engine := shuttle.NewEngine()
	err := engine.Run(context.Background(), []shuttle.Job{
		{
			Name:   "test",
			Action: &testAction{called: &called},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !called {
		t.Error("expected action to be called")
	}
}
