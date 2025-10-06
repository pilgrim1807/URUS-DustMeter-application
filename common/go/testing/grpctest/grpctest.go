package grpctest

import (
	"context"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
)

// Server ...
type Server struct {
	GRPCServer *grpc.Server
	Listener   net.Listener
}

// New ...
func New(opts ...grpc.ServerOption) *Server {
	return &Server{
		GRPCServer: grpc.NewServer(opts...),
		Listener:   bufconn.Listen(1024 * 1024),
	}
}

// Close ...
func (s *Server) Close() error {
	s.Listener.Close()
	s.GRPCServer.Stop()

	return nil
}

// DialContext ...
func (s *Server) DialContext(ctx context.Context) (*grpc.ClientConn, error) {
	return grpc.DialContext(ctx, "bufnet", grpc.WithContextDialer(s.dial), grpc.WithTransportCredentials(insecure.NewCredentials()))
}

func (s *Server) dial(context.Context, string) (net.Conn, error) {
	return s.Listener.(*bufconn.Listener).Dial()
}

// Run ...
func (s *Server) Run() error {
	go func() {
		_ = s.GRPCServer.Serve(s.Listener)
	}()

	return nil
}
