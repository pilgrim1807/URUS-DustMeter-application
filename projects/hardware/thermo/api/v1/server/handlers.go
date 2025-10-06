package server

import (
	"context"

	"google.golang.org/protobuf/types/known/emptypb"

	"urus.city/projects/hardware/thermo/api/v1/pb"
)

// GetHeaterState implements proto.ThermoService.
func (s *Server) GetHeaterState(ctx context.Context, _ *emptypb.Empty) (*pb.GetHeaterStateResponse, error) {
	enabled := s.svc.IsEnabled()

	return &pb.GetHeaterStateResponse{
		Enabled: enabled,
	}, nil
}
