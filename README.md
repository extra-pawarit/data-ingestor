# GCS to Kvrocks Ingestor (Go)

A high-performance data ingestion service that transfers Parquet data from Google Cloud Storage to Kvrocks.

## Features
- **ADC Support:** Uses Application Default Credentials for GCS access.
- **Parquet Support:** Reads `.parquet` and `.snappy.parquet` files.
- **Batch Processing:** Uses Redis Pipelines (default 10k batch) for high throughput.
- **Reconciliation:** Automatically cleans up stale keys in the same namespace using `SCAN` + `UNLINK`.
- **Multi-Namespace:** Supports data isolation via configurable key prefixes.

## Configuration
Configuration can be managed via `config.yaml` or Environment Variables.

| Variable | Config Key | Default | Description |
|----------|------------|---------|-------------|
| `GCS_BUCKET` | `gcs.bucket` | - | GCS Bucket name |
| `GCS_PREFIX` | `gcs.prefix` | - | GCS object prefix |
| `KVROCKS_ADDRESS` | `kvrocks.address` | `localhost:6666` | Kvrocks host:port |
| `KVROCKS_BATCH_SIZE` | `kvrocks.batch_size` | `10000` | Pipeline batch size |
| `NAMESPACE` | `namespace` | - | Key prefix (e.g., project:dataset) |

## Usage

### 1. Set up Credentials
Ensure you have ADC set up:
```bash
gcloud auth application-default login
```

### 2. Run the Service
```bash
go run cmd/ingestor/main.go
```

## How Reconciliation Works
This service implements the **SCAN + UNLINK** strategy:
1. During ingestion, every key added to Kvrocks is also added to a temporary Redis set.
2. After the ingestion finishes, the service scans all keys in the database matching the `namespace:*` pattern.
3. Any key found that is **NOT** in the temporary "active" set is considered stale and is removed using `UNLINK`.
4. This ensures that if a key was present in a previous run but is missing in the current Parquet files, it will be deleted.
