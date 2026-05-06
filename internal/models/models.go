package models

// Row represents a single record in the Parquet file.
// Adjust the tags to match your actual Parquet schema.
type Row struct {
	Key   string `parquet:"key"`
	Value string `parquet:"value"`
}
