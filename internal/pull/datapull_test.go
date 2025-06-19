package pull_test

import (
	"context"
	"testing"

	"github.com/cofogo/shuttle/internal/pull"
)

type mockSource struct{}

func (m *mockSource) Fetch(ctx context.Context) ([]byte, error) {
	return []byte(`[1]`), nil
}

type mockParser struct{}

func (p *mockParser) Parse(data []byte) ([]int, error) {
	return []int{1}, nil
}

type mockPersister struct {
	called bool
}

func (p *mockPersister) Persist(ctx context.Context, rec int) error {
	p.called = true
	return nil
}

func TestDataPull_Run(t *testing.T) {
	persister := &mockPersister{}
	dp := pull.NewDataPull("test", &mockSource{}, &mockParser{}, persister)

	err := dp.Run(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !persister.called {
		t.Errorf("expected persist to be called")
	}
}
