package gcs

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"cloud.google.com/go/storage"
	"google.golang.org/api/iterator"
)

type Downloader struct {
	client *storage.Client
}

func NewDownloader(ctx context.Context) (*Downloader, error) {
	client, err := storage.NewClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create storage client: %w", err)
	}
	return &Downloader{client: client}, nil
}

func (d *Downloader) DownloadFiles(ctx context.Context, bucket, prefix, localDir string) ([]string, error) {
	if err := os.MkdirAll(localDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create local dir: %w", err)
	}

	it := d.client.Bucket(bucket).Objects(ctx, &storage.Query{Prefix: prefix})
	var downloadedFiles []string

	for {
		attrs, err := it.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to list objects: %w", err)
		}

		// Skip directories or empty objects
		if attrs.Size == 0 {
			continue
		}

		localPath := filepath.Join(localDir, filepath.Base(attrs.Name))
		if err := d.downloadFile(ctx, bucket, attrs.Name, localPath); err != nil {
			return nil, err
		}
		downloadedFiles = append(downloadedFiles, localPath)
	}

	return downloadedFiles, nil
}

func (d *Downloader) downloadFile(ctx context.Context, bucket, object, dest string) error {
	rc, err := d.client.Bucket(bucket).Object(object).NewReader(ctx)
	if err != nil {
		return fmt.Errorf("failed to create reader for %s: %w", object, err)
	}
	defer rc.Close()

	f, err := os.Create(dest)
	if err != nil {
		return fmt.Errorf("failed to create file %s: %w", dest, err)
	}
	defer f.Close()

	if _, err := io.Copy(f, rc); err != nil {
		return fmt.Errorf("failed to copy data for %s: %w", object, err)
	}

	return nil
}

func (d *Downloader) Close() error {
	return d.client.Close()
}
