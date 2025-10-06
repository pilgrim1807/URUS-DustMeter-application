package client

import (
	"context"

	"github.com/pkg/errors"
	"github.com/samber/lo"
	"google.golang.org/protobuf/types/known/emptypb"

	"urus.city/projects/hardware/deviceproxy/api/v1/pb"
	"urus.city/projects/hardware/deviceproxy/models"
	"urus.city/projects/hardware/engine/data"
)

// ListDevices retrieves all devices and their output channels.
func (c *Client) ListDevices(ctx context.Context) ([]models.Device, error) {
	resp, err := c.client.ListDevices(ctx, &emptypb.Empty{})
	if err != nil {
		return nil, errors.Wrapf(err, "list devices")
	}

	return lo.Map(resp.Devices, func(d *pb.Device, _ int) models.Device {
		return models.Device{
			Name:     d.Name,
			Channels: d.Channels,
		}
	}), nil
}

// PollDevice polls a device with the specified name.
func (c *Client) PollDevice(ctx context.Context, deviceName string) (data.Values, error) {
	resp, err := c.client.PollDevice(ctx, &pb.PollDeviceRequest{DeviceName: deviceName})
	if err != nil {
		return nil, errors.Wrapf(err, "poll device '%v'", deviceName)
	}

	return resp.Values, nil
}
