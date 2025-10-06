package service

import (
	"context"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"

	"urus.city/projects/hardware/deviceproxy/devices"
	"urus.city/projects/hardware/deviceproxy/models"
	"urus.city/projects/hardware/engine/data"
)

// DeviceProxyService is a collection of named devices with methods for
// listing and polling them.
type DeviceProxyService struct {
	devices             map[string]devices.PollableDevice
	getConfigRevisionFn func() string
}

// New creates new instance of DeviceProxyService.
// The devices map should not be modified from the outside after being passing
// to New(). The getConfigRevisionFn param is used to track config revision
// changes (see the GRPC API server/client).
func New(
	devices map[string]devices.PollableDevice,
	getConfigRevisionFn func() string,
) *DeviceProxyService {
	return &DeviceProxyService{
		devices:             devices,
		getConfigRevisionFn: getConfigRevisionFn,
	}
}

// GetConfigRevision ...
func (svc *DeviceProxyService) GetConfigRevision() string {
	return svc.getConfigRevisionFn()
}

// ListDevices lists all available devices with their output channels. If a
// device fails when asked for its channels, it's skipped.
func (svc *DeviceProxyService) ListDevices(ctx context.Context) ([]models.Device, error) {
	devices := make([]models.Device, 0, len(svc.devices))

	for name, dev := range svc.devices {
		// NB: (perf) if this polling gets expensive, we can cache the final
		// devices list.
		channels, err := dev.OutputChannels(ctx)
		if err != nil {
			log.Errorf(
				"failed to get output channels for device `%s`: %s; skipping device",
				name,
				err,
			)
			continue
		}

		devices = append(devices, models.Device{
			Name:     name,
			Channels: channels,
		})
	}

	return devices, nil
}

// PollDevice polls a device with the given name. If there's no device with
// such a name, it's an error.
func (svc *DeviceProxyService) PollDevice(ctx context.Context, name string) (data.Values, error) {
	dev, ok := svc.devices[name]
	if !ok {
		return nil, errors.Errorf("device `%s` not found", name)
	}

	vals, err := dev.Poll(ctx)
	if err != nil {
		return nil, errors.Wrapf(err, "poll device `%s`", name)
	}

	return vals, err
}
