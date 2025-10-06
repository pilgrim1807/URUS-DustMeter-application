package blob

import (
	"context"
	"io"
	"time"
)

// Repository ...
type Repository interface {
	Put(ctx context.Context, path string, rd io.Reader, size int64) error
	Get(ctx context.Context, path string) (io.Reader, error)
	GetSignedURL(ctx context.Context, path string, expAt time.Time) (string, error)
	GetPublicURL(ctx context.Context, path string) (string, error)
}
