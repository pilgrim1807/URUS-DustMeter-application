package server

import (
	"net"

	grpclogging "github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/logging"
	grpcrecovery "github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/recovery"
	"github.com/sirupsen/logrus"
	"google.golang.org/grpc"

	"urus.city/projects/hardware/deviceproxy/api/v1/pb"
)

// Server is a device proxy server.
// Internally it serves requests with a GRPC server and passes them to the
// underlying device proxy service implementation.
type Server struct {
	grpcServer *grpc.Server
	svc        DeviceProxyService
}

// ConfigRevisionHeaderKey is the header key used by the server and client to
// to communicate server config revision (to detect its changes on the client).
const ConfigRevisionHeaderKey = "x-config-revision"

// New creates a new device proxy server.
func New(svc DeviceProxyService) *Server {
	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			grpclogging.UnaryServerInterceptor(
				interceptorLogger(logrus.StandardLogger()), getLoggerOpts()...,
			),
			grpcrecovery.UnaryServerInterceptor(),
			newConfigRevisionInterceptor(svc),
		),
	)

	srv := &Server{
		grpcServer: grpcServer,
		svc:        svc,
	}

	pb.RegisterDeviceProxyServiceServer(srv.grpcServer, srv)

	return srv
}

// Serve is delegated to grpc.Server::Serve().
func (s *Server) Serve(lis net.Listener) error {
	return s.grpcServer.Serve(lis)
}

// Stop is delegated to grpc.Server::Stop().
func (s *Server) Stop() {
	s.grpcServer.Stop()
}

// GracefulStop is delegated to grpc.Server::GracefulStop().
func (s *Server) GracefulStop() {
	s.grpcServer.GracefulStop()
}
