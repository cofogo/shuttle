package pull_test

import (
	"context"
	"errors"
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

type mockPersister struct{ called bool }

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

type failSource struct{}

func (f *failSource) Fetch(ctx context.Context) ([]byte, error) {
	return nil, errors.New("fetch error")
}

type failParser struct{}

func (f *failParser) Parse(data []byte) ([]int, error) {
	return nil, errors.New("parse error")
}

type failPersister struct{}

func (f *failPersister) Persist(ctx context.Context, rec int) error {
	return errors.New("persist error")
}

func TestDataPull_FetchFails(t *testing.T) {
	dp := pull.NewDataPull("fail", &failSource{}, &mockParser{}, &mockPersister{})
	err := dp.Run(context.Background())
	if err == nil {
		t.Error("expected fetch error, got nil")
	}
}

func TestDataPull_ParseFails(t *testing.T) {
	dp := pull.NewDataPull("fail-parse", &mockSource{}, &failParser{}, &mockPersister{})
	err := dp.Run(context.Background())
	if err == nil {
		t.Error("expected parse error, got nil")
	}
}

func TestDataPull_PersistFails(t *testing.T) {
	dp := pull.NewDataPull("fail-persist", &mockSource{}, &mockParser{}, &failPersister{})
	err := dp.Run(context.Background())
	if err == nil {
		t.Error("expected persist error, got nil")
	}
}
