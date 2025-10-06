package s3

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	minio "github.com/minio/minio-go/v7"
	log "github.com/sirupsen/logrus"

	"urus.city/common/go/repositories/blob"
)

var _ blob.Repository = (*s3)(nil)

type s3 struct {
	bucket          string
	publicURLPrefix string
	client          *minio.Client
}

// New ...
func New(client *minio.Client, bucket, publicURLPrefix string) blob.Repository {
	return &s3{
		bucket:          bucket,
		publicURLPrefix: publicURLPrefix,
		client:          client,
	}
}

func (s *s3) Put(ctx context.Context, path string, rd io.Reader, length int64) error {
	path = sanitizePath(path)

	ui, err := s.client.PutObject(ctx, s.bucket, path, rd, int64(length), minio.PutObjectOptions{})
	if err != nil {
		return err
	}

	log.WithFields(log.Fields{
		"etag":       ui.ETag,
		"bucket":     ui.Bucket,
		"size":       ui.Size,
		"version_id": ui.VersionID,
	}).Tracef("S3 file upload")
	return nil
}

func (s *s3) Get(ctx context.Context, path string) (io.Reader, error) {
	path = sanitizePath(path)
	return s.client.GetObject(ctx, s.bucket, sanitizePath(path), minio.GetObjectOptions{})
}

func (s *s3) GetSignedURL(ctx context.Context, path string, expAt time.Time) (string, error) {
	path = sanitizePath(path)
	u, err := s.client.PresignedGetObject(ctx, s.bucket, path, time.Until(expAt), url.Values{})
	if err != nil {
		return "", err
	}
	return u.String(), nil
}

func (s *s3) GetPublicURL(ctx context.Context, path string) (string, error) {
	path = sanitizePath(path)
	return fmt.Sprintf("%s/%s", s.publicURLPrefix, path), nil
}

func sanitizePath(s string) string {
	return strings.TrimPrefix(s, "/")
}
