package deviceproxy

import (
	"context"

	"urus.city/projects/hardware/deviceproxy/models"
	"urus.city/projects/hardware/engine/data"
)

// Client is the device proxy client interface.
type Client interface {
	ListDevices(context.Context) ([]models.Device, error)
	PollDevice(context.Context, string) (data.Values, error)
}
