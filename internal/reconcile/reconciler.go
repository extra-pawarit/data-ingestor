package reconcile

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type Reconciler struct {
	client    *redis.Client
	logger    *zap.Logger
	namespace string
}

func NewReconciler(client *redis.Client, logger *zap.Logger, namespace string) *Reconciler {
	return &Reconciler{
		client:    client,
		logger:    logger,
		namespace: namespace,
	}
}

// CleanupStaleKeys scans keys in the namespace and unlinks those not in the active set.
func (r *Reconciler) CleanupStaleKeys(ctx context.Context, activeKeysSet string) error {
	r.logger.Info("Starting reconciliation cleanup", zap.String("namespace", r.namespace))

	iter := r.client.Scan(ctx, 0, fmt.Sprintf("%s:*", r.namespace), 1000).Iterator()
	count := 0
	deleted := 0

	for iter.Next(ctx) {
		key := iter.Val()
		
		// Skip the active keys set itself
		if key == activeKeysSet {
			continue
		}

		// Check if key is in the active set
		isMember, err := r.client.SIsMember(ctx, activeKeysSet, key).Result()
		if err != nil {
			r.logger.Error("Failed to check membership", zap.String("key", key), zap.Error(err))
			continue
		}

		if !isMember {
			// Key is stale, unlink it
			if err := r.client.Unlink(ctx, key).Err(); err != nil {
				r.logger.Error("Failed to unlink key", zap.String("key", key), zap.Error(err))
			} else {
				deleted++
			}
		}
		count++

		if count%10000 == 0 {
			r.logger.Info("Reconciliation in progress", zap.Int("scanned", count), zap.Int("unlinked", deleted))
			// Throttle slightly to avoid overwhelming DB
			time.Sleep(100 * time.Millisecond)
		}
	}

	if err := iter.Err(); err != nil {
		return fmt.Errorf("scan error: %w", err)
	}

	r.logger.Info("Reconciliation completed", zap.Int("scanned", count), zap.Int("unlinked", deleted))
	return nil
}
