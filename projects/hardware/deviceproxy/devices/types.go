package devices

import (
	"context"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

// PollableDevice is a common interface for device drivers.
type PollableDevice interface {
	// Poll polls the device for data.
	// This method must be implemented in thread safe manner.
	Poll(context.Context) (data.Values, error)
	// OutputChannels returns output channels supported by device.
	// This method must be implemented in thread safe manner.
	OutputChannels(context.Context) ([]schema.Channel, error)
}
