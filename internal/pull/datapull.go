package pull

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/cofogo/cofogo-cli/internal/shuttle/internal/engine"
)

type DataPull[T any] struct {
	name      string
	source    DataSource
	parser    DataParser[T]
	persister DataPersister[T]
	logger    *log.Logger
}

func NewDataPull[T any](
	name string,
	source DataSource,
	parser DataParser[T],
	persister DataPersister[T],
) engine.Action {
	logger := log.New(os.Stdout,
		fmt.Sprintf("[DataPullAction: %s] ", name),
		log.LstdFlags,
	)

	return &DataPull[T]{
		name:      name,
		source:    source,
		parser:    parser,
		persister: persister,
		logger:    logger,
	}
}

func (a *DataPull[T]) Run(ctx context.Context) error {
	a.logger.Println("Executing DataPull action...")

	rawData, err := a.source.Fetch(ctx)
	if err != nil {
		return fmt.Errorf("fetch failed: %w", err)
	}

	records, err := a.parser.Parse(rawData)
	if err != nil {
		return fmt.Errorf("parse failed: %w", err)
	}
	a.logger.Printf("Parsed %d records.", len(records))

	for i, record := range records {
		if err := a.persister.Persist(ctx, record); err != nil {
			return fmt.Errorf("failed persisting record #%d: %w", i+1, err)
		}
	}

	a.logger.Println("DataPull action completed successfully.")
	return nil
}
