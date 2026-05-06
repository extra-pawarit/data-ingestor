package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/parquet-go/parquet-go"
)

type Row struct {
	Key   string `parquet:"key"`
	Value string `parquet:"value"`
}

func main() {
	filePath := "mock_data.snappy.parquet"
	f, err := os.Create(filePath)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	// Create a writer with Snappy compression
	writer := parquet.NewWriter(f, parquet.SchemaOf(Row{}), parquet.Compression(&parquet.Snappy))

	// Generate 100 mock rows
	for i := 1; i <= 100; i++ {
		key := fmt.Sprintf("user_%05d", i)
		
		// Mock credit score payload
		payload := map[string]interface{}{
			"score":      600 + (i % 250),
			"grade":      []string{"C", "B", "A", "A+"}[i%4],
			"updated_at": "2024-04-29T10:00:00Z",
			"project":    "credit-score",
		}
		
		jsonBytes, _ := json.Marshal(payload)
		
		row := Row{
			Key:   key,
			Value: string(jsonBytes),
		}

		if err := writer.Write(row); err != nil {
			log.Fatal(err)
		}
	}

	if err := writer.Close(); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Successfully created %s with 100 rows\n", filePath)
}
