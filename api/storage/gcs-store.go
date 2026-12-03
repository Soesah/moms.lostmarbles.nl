package storage

import (
	"context"
	"fmt"
	"io"

	gcs "cloud.google.com/go/storage"
)

// GCSStore reuses a client owned by the caller for all bucket operations.
type GCSStore struct {
	bucket *gcs.BucketHandle
}

func NewGCSStore(client *gcs.Client, bucket string) *GCSStore {
	return &GCSStore{bucket: client.Bucket(bucket)}
}

func (s *GCSStore) Get(ctx context.Context, name string) ([]byte, error) {
	path := "data/" + name
	reader, err := s.bucket.Object(path).NewReader(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w %s", err, path)
	}
	defer reader.Close()
	return io.ReadAll(reader)
}

func (s *GCSStore) Put(ctx context.Context, name string, data []byte) error {
	writer := s.bucket.Object("data/" + name).NewWriter(ctx)
	if _, err := writer.Write(data); err != nil {
		_ = writer.Close()
		return err
	}
	return writer.Close()
}

func (s *GCSStore) Delete(ctx context.Context, name string) error {
	return s.bucket.Object("data/" + name).Delete(ctx)
}
