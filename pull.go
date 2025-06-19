package shuttle

import "github.com/cofogo/cofogo-cli/internal/shuttle/internal/pull"

// PullDataSource defines a source from which to fetch raw data.
type PullDataSource = pull.DataSource

// PullDataParser[T] defines how to parse raw data into type T.
type PullDataParser[T any] = pull.DataParser[T]

// PullDataPersister[T] defines how to persist parsed records of type T.
type PullDataPersister[T any] = pull.DataPersister[T]

// NewDataPull constructs a generic Action for pulling and persisting data of type T.
func NewDataPull[T any](
	name string,
	source PullDataSource,
	parser PullDataParser[T],
	persister PullDataPersister[T],
) Action {
	return pull.NewDataPull(name, source, parser, persister)
}
