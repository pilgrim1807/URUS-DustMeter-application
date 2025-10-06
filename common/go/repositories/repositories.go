package repositories

import (
	"context"

	"cloud.google.com/go/storage"
	"github.com/kelseyhightower/envconfig"
	minio "github.com/minio/minio-go/v7"
	minioCreds "github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/pkg/errors"

	"urus.city/common/go/repositories/blob"
	gcsRepo "urus.city/common/go/repositories/blob/gcs"
	s3Repo "urus.city/common/go/repositories/blob/s3"
)

// NewBlobRepository ...
func NewBlobRepository(ctx context.Context, repoKind, bucket string) (blob.Repository, error) {
	switch repoKind {
	case "gs":
		gcsCli, err := storage.NewClient(ctx)
		if err != nil {
			return nil, err
		}

		return gcsRepo.New(gcsCli, bucket), nil
	case "s3":
		type s3config struct {
			Endpoint        string `envconfig:"S3_ENDPOINT" required:"true"`
			Region          string `envconfig:"S3_REGION" required:"true"`
			AccessKeyID     string `envconfig:"S3_ACCESS_KEY_ID" required:"true"`
			SecretKey       string `envconfig:"S3_SECRET_KEY" required:"true" secret:"true"`
			PublicURLPrefix string `envconfig:"S3_PUBLIC_URL_PREFIX"`
		}

		s3cfg := s3config{}
		err := envconfig.Process("", &s3cfg)
		if err != nil {
			return nil, err
		}

		minioCli, err := minio.New(s3cfg.Endpoint, &minio.Options{
			Creds:  minioCreds.NewStaticV4(s3cfg.AccessKeyID, s3cfg.SecretKey, ""),
			Region: s3cfg.Region,
		})
		if err != nil {
			return nil, err
		}
		return s3Repo.New(minioCli, bucket, s3cfg.PublicURLPrefix), nil
	default:
		return nil, errors.Errorf("unexpected repository kind: `%s`", repoKind)
	}
}
