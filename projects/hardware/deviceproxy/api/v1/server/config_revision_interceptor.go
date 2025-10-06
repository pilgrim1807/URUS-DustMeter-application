package server

import (
	"context"

	"github.com/pkg/errors"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type configRevisionProvider interface {
	GetConfigRevision() string
}

func newConfigRevisionInterceptor(crp configRevisionProvider) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		res, err := handler(ctx, req)
		if err != nil {
			return nil, err
		}

		err = grpc.SetHeader(ctx, metadata.New(map[string]string{
			ConfigRevisionHeaderKey: crp.GetConfigRevision(),
		}))
		if err != nil {
			return nil, errors.Wrapf(err, "set config revision header")
		}

		return res, nil
	}
}
