package grpc

import (
	"context"

	grpcMiddleware "github.com/grpc-ecosystem/go-grpc-middleware/v2"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"urus.city/common/go/errs"
)

func errorMapper(err error) error {
	if errs.IsValidationErrors(err) {
		return status.Error(codes.InvalidArgument, "bad request data: "+err.Error())
	}

	if errs.IsNotFoundError(err) {
		return status.Error(codes.NotFound, "not found")
	}

	if errs.IsUnauthorizedError(err) {
		return status.Error(codes.Unauthenticated, "authentication required")
	}

	return err
}

// UnaryServerInterceptor ...
func UnaryServerInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		i, err := handler(ctx, req)
		return i, errorMapper(err)
	}
}

// StreamServerInterceptor ...
func StreamServerInterceptor() grpc.StreamServerInterceptor {
	return func(srv interface{}, stream grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		wrapped := grpcMiddleware.WrapServerStream(stream)
		wrapped.WrappedContext = stream.Context()

		return errorMapper(
			handler(srv, wrapped),
		)
	}
}
