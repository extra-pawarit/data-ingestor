package kvrocks

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

type Writer struct {
	client    *redis.Client
	batchSize int
	pipe      redis.Pipeliner
	count     int
	namespace string
	activeSet string
}

func NewWriter(addr, password string, db int, batchSize int, namespace string, activeSet string) *Writer {
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	return &Writer{
		client:    rdb,
		batchSize: batchSize,
		pipe:      rdb.Pipeline(),
		namespace: namespace,
		activeSet: activeSet,
	}
}

func (w *Writer) Set(ctx context.Context, key, value string) error {
	fullKey := fmt.Sprintf("%s:%s", w.namespace, key)
	w.pipe.Set(ctx, fullKey, value, 0)
	
	if w.activeSet != "" {
		w.pipe.SAdd(ctx, w.activeSet, fullKey)
	}

	w.count++

	if w.count >= w.batchSize {
		return w.Flush(ctx)
	}
	return nil
}

func (w *Writer) Flush(ctx context.Context) error {
	if w.count == 0 {
		return nil
	}

	_, err := w.pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("failed to flush pipeline: %w", err)
	}

	w.count = 0
	return nil
}

func (w *Writer) Close() error {
	return w.client.Close()
}

func (w *Writer) GetClient() *redis.Client {
	return w.client
}
