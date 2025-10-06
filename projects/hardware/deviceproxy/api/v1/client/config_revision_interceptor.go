package client

import (
	"context"
	"fmt"

	"github.com/pkg/errors"
	"golang.org/x/exp/slices"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"

	"urus.city/projects/hardware/deviceproxy/api/v1/server"
)

func newConfigRevisionInterceptor(cfgh ServerConfigChangeHandler) grpc.UnaryClientInterceptor {
	rc := newConfigRevisionChecker(cfgh)

	return func(
		ctx context.Context,
		method string,
		req, reply any,
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		header := metadata.MD{}
		opts = append(slices.Clone(opts), grpc.Header(&header))

		err := invoker(ctx, method, req, reply, cc, opts...)
		if err != nil {
			return err
		}

		cfgRev, err := getCfgRevFromHeader(header)
		if err != nil {
			return errors.Wrapf(err, "get config revision from header")
		}

		err = rc.CheckConfigRevision(cfgRev)
		if err != nil {
			return errors.Wrapf(err, "check config revision")
		}

		return nil
	}
}

func getCfgRevFromHeader(md metadata.MD) (string, error) {
	cfgRevs := md.Get(server.ConfigRevisionHeaderKey)
	if len(cfgRevs) == 0 {
		return "", fmt.Errorf("config revision header '%v' is absent in the response", server.ConfigRevisionHeaderKey)
	}

	cfgRev := cfgRevs[0]
	if cfgRev == "" {
		return "", fmt.Errorf("config revision is empty")
	}

	return cfgRev, nil
}
