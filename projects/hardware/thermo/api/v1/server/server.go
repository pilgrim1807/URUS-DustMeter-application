package server

import (
	"net"

	"google.golang.org/grpc"

	"urus.city/projects/hardware/thermo/api/v1/pb"
)

// Server is a grpc server for thermo service.
type Server struct {
	grpcServer *grpc.Server
	svc        HeaterService
}

// New creates a new thermo server.
func New(svc HeaterService) *Server {
	grpcServer := grpc.NewServer()

	srv := &Server{
		grpcServer: grpcServer,
		svc:        svc,
	}

	pb.RegisterThermoServiceServer(srv.grpcServer, srv)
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
