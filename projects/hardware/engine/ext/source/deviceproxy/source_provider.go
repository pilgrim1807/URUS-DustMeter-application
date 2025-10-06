package deviceproxy

import (
	"context"

	"github.com/pkg/errors"
	"github.com/samber/lo"

	"urus.city/projects/hardware/deviceproxy/models"
	"urus.city/projects/hardware/engine/source"
)

// SourceProvider is a factory-like facility for making pollable sources which
// represent devices owned by the device proxy.
type SourceProvider struct {
	client  Client
	devices []models.Device
}

// NewSourceProvider creates a new source provider.
// On init, it fetches all avaliable devices from the device proxy using the
// client. This list is never updated. So if you want it refreshed, you have
// to re-create the provider.
func NewSourceProvider(ctx context.Context, client Client) (*SourceProvider, error) {
	devices, err := client.ListDevices(ctx)
	if err != nil {
		return nil, errors.Wrapf(err, "list devices")
	}

	return &SourceProvider{
		client:  client,
		devices: devices,
	}, nil
}

// NewSource creates a pollable source for the given device name. If there is
// no device with such name, it's an error.
// NB: it only searches for devices in a device list which was prefetched
// during the call to NewSourceProvider. If it wasn't there at the moment, it
// won't find it.
func (sp *SourceProvider) NewSource(deviceName string) (source.PollableSource, error) {
	device, found := lo.Find(sp.devices, func(device models.Device) bool {
		return device.Name == deviceName
	})
	if !found {
		return nil, newNoSuchDeviceError(deviceName, sp.devices)
	}

	return newSource(sp.client, device.Name, device.Channels), nil
}
