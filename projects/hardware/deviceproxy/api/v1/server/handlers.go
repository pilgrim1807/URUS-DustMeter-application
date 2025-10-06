package server

import (
	"context"

	"github.com/pkg/errors"
	"github.com/samber/lo"
	"google.golang.org/protobuf/types/known/emptypb"

	"urus.city/projects/hardware/deviceproxy/api/v1/pb"
	"urus.city/projects/hardware/deviceproxy/models"
)

// ListDevices implements proto.DeviceProxyServiceServer.
func (s *Server) ListDevices(ctx context.Context, _ *emptypb.Empty) (*pb.ListDevicesResponse, error) {
	devs, err := s.svc.ListDevices(ctx)
	if err != nil {
		return nil, errors.Wrapf(err, "list devices")
	}

	return &pb.ListDevicesResponse{
		Devices: lo.Map(devs, func(d models.Device, _ int) *pb.Device {
			return &pb.Device{
				Name:     d.Name,
				Channels: d.Channels,
			}
		}),
	}, nil
}

// PollDevice implements proto.DeviceProxyServiceServer.
func (s *Server) PollDevice(ctx context.Context, req *pb.PollDeviceRequest) (*pb.PollDeviceResponse, error) {
	vals, err := s.svc.PollDevice(ctx, req.DeviceName)
	if err != nil {
		return nil, errors.Wrapf(err, "poll device '%v'", req.DeviceName)
	}

	return &pb.PollDeviceResponse{
		Values: vals,
	}, nil
}
