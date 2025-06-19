package pull

import "context"

type DataSource interface {
	Fetch(ctx context.Context) ([]byte, error)
}

type DataParser[T any] interface {
	Parse([]byte) ([]T, error)
}

type DataPersister[T any] interface {
	Persist(ctx context.Context, record T) error
}
