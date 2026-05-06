package parquet

import (
	"context"
	"fmt"
	"io"
	"os"

	"cda-data-ingest/internal/models"
	"github.com/parquet-go/parquet-go"
)

type Reader struct{}

func NewReader() *Reader {
	return &Reader{}
}

func (r *Reader) Read(ctx context.Context, filePath string, handleRow func(models.Row) error) error {
	f, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open parquet file: %w", err)
	}
	defer f.Close()

	pf := parquet.NewReader(f)
	defer pf.Close()

	for {
		var row models.Row
		err := pf.Read(&row)
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("failed to read parquet row: %w", err)
		}

		if err := handleRow(row); err != nil {
			return err
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
	}

	return nil
}
