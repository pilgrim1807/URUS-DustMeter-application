package gcs

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"cloud.google.com/go/storage"

	"urus.city/common/go/repositories/blob"
)

const (
	publicURLFormat = "https://storage.googleapis.com/%s/%s"
)

var _ blob.Repository = (*gcs)(nil)

// GCS ...
type gcs struct {
	bucket string
	client *storage.Client
}

// New ...
func New(client *storage.Client, bucket string) blob.Repository {
	return &gcs{
		bucket: bucket,
		client: client,
	}
}

func (g *gcs) Put(ctx context.Context, path string, rd io.Reader, _ int64) error {
	path = sanitizePath(path)

	wc := g.client.Bucket(g.bucket).Object(path).NewWriter(ctx)
	defer wc.Close()

	_, err := io.Copy(wc, rd)
	return err
}

func (g *gcs) Get(ctx context.Context, path string) (io.Reader, error) {
	path = sanitizePath(path)

	return g.client.Bucket(g.bucket).Object(path).NewReader(ctx)
}

func (g *gcs) GetSignedURL(ctx context.Context, path string, expAt time.Time) (string, error) {
	path = sanitizePath(path)

	return storage.SignedURL(g.bucket, path, &storage.SignedURLOptions{
		Scheme:  storage.SigningSchemeV4,
		Method:  "GET",
		Expires: expAt,
	})
}

func (g *gcs) GetPublicURL(ctx context.Context, path string) (string, error) {
	path = sanitizePath(path)

	obj := g.client.Bucket(g.bucket).Object(path)

	err := obj.ACL().Set(ctx, storage.AllUsers, storage.RoleReader)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf(publicURLFormat, g.bucket, path), nil
}

func sanitizePath(s string) string {
	return strings.TrimPrefix(s, "/")
}
