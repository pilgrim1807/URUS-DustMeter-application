package client

import (
	"context"

	"urus.city/projects/hardware/deviceproxy/models"
	"urus.city/projects/hardware/engine/data"
)

// DeviceProxyService is the interface of the underlying service.
// Here it's used for tests only.
type DeviceProxyService interface {
	GetConfigRevision() string

	ListDevices(context.Context) ([]models.Device, error)
	PollDevice(context.Context, string) (data.Values, error)
}
