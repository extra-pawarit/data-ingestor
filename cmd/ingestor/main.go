package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"cda-data-ingest/internal/config"
	"cda-data-ingest/internal/ingest"

	"go.uber.org/zap"
)

func main() {
	// Initialize logger
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatalf("failed to initialize logger: %v", err)
	}
	defer logger.Sync()

	// Load config
	cfg, err := config.LoadConfig()
	if err != nil {
		logger.Fatal("failed to load config", zap.Error(err))
	}

	// Create context with signal handling
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Run orchestrator
	orch := ingest.NewOrchestrator(cfg, logger)
	if err := orch.Run(ctx); err != nil {
		logger.Fatal("ingestion failed", zap.Error(err))
	}

	logger.Info("Ingestor finished successfully")
}
