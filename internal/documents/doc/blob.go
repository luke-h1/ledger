package doc

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"sync/atomic"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type Blob interface {
	Put(ctx context.Context, key string, body []byte) error
}

type DirBlob struct {
	Dir string
}

func (b DirBlob) Put(_ context.Context, key string, body []byte) error {
	path := filepath.Join(b.Dir, key)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, body, 0o644)
}

type MinIOBlob struct {
	client      *minio.Client
	bucket      string
	bucketReady atomic.Bool
}

func NewMinIOBlob(endpoint, access, secret, bucket string) (*MinIOBlob, error) {
	client, err := minio.New(endpoint, &minio.Options{Creds: credentials.NewStaticV4(access, secret, "")})
	if err != nil {
		return nil, err
	}
	return &MinIOBlob{client: client, bucket: bucket}, nil
}

func (b *MinIOBlob) Put(ctx context.Context, key string, body []byte) error {
	if err := b.ensureBucket(ctx); err != nil {
		return err
	}
	_, err := b.client.PutObject(ctx, b.bucket, key, bytes.NewReader(body), int64(len(body)), minio.PutObjectOptions{ContentType: "text/plain"})
	return err
}

func (b *MinIOBlob) ensureBucket(ctx context.Context) error {
	if b.bucketReady.Load() {
		return nil
	}
	exists, err := b.client.BucketExists(ctx, b.bucket)
	if err != nil {
		return err
	}
	if !exists {
		if err := b.client.MakeBucket(ctx, b.bucket, minio.MakeBucketOptions{}); err != nil {
			return err
		}
	}
	b.bucketReady.Store(true)
	return nil
}
