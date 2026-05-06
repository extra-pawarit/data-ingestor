package ingest

import (
	"context"
	"fmt"
	"os"

	"cda-data-ingest/internal/config"
	"cda-data-ingest/internal/gcs"
	"cda-data-ingest/internal/kvrocks"
	"cda-data-ingest/internal/models"
	"cda-data-ingest/internal/parquet"
	"cda-data-ingest/internal/reconcile"

	"go.uber.org/zap"
)

type Orchestrator struct {
	cfg    *config.Config
	logger *zap.Logger
}

func NewOrchestrator(cfg *config.Config, logger *zap.Logger) *Orchestrator {
	return &Orchestrator{cfg: cfg, logger: logger}
}

func (o *Orchestrator) Run(ctx context.Context) error {
	o.logger.Info("Starting ingestion process", zap.String("namespace", o.cfg.Namespace))

	// 1. Initialize Clients
	downloader, err := gcs.NewDownloader(ctx)
	if err != nil {
		return err
	}
	defer downloader.Close()

	activeSet := fmt.Sprintf("%s:active_keys:%d", o.cfg.Namespace, os.Getpid())
	writer := kvrocks.NewWriter(
		o.cfg.Kvrocks.Address,
		o.cfg.Kvrocks.Password,
		o.cfg.Kvrocks.DB,
		o.cfg.Kvrocks.BatchSize,
		o.cfg.Namespace,
		activeSet,
	)
	defer writer.Close()

	// 2. Download Files
	localFiles, err := downloader.DownloadFiles(ctx, o.cfg.GCS.Bucket, o.cfg.GCS.Prefix, o.cfg.GCS.LocalPath)
	if err != nil {
		return fmt.Errorf("download failed: %w", err)
	}
	defer o.cleanupLocalFiles(localFiles)

	// 3. Process Files
	reader := parquet.NewReader()
	for _, file := range localFiles {
		o.logger.Info("Processing file", zap.String("path", file))
		err := reader.Read(ctx, file, func(row models.Row) error {
			return writer.Set(ctx, row.Key, row.Value)
		})
		if err != nil {
			return fmt.Errorf("failed to process file %s: %w", file, err)
		}
	}

	// 4. Final Flush
	if err := writer.Flush(ctx); err != nil {
		return err
	}

	// 5. Reconciliation (SCAN + UNLINK)
	reconciler := reconcile.NewReconciler(writer.GetClient(), o.logger, o.cfg.Namespace)
	if err := reconciler.CleanupStaleKeys(ctx, activeSet); err != nil {
		o.logger.Error("Reconciliation failed", zap.Error(err))
	}

	// 6. Cleanup active set
	writer.GetClient().Del(ctx, activeSet)

	o.logger.Info("Ingestion process completed successfully")
	return nil
}

func (o *Orchestrator) cleanupLocalFiles(files []string) {
	for _, f := range files {
		os.Remove(f)
	}
}
