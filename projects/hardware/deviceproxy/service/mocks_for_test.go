package service

import (
	"context"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

// PollableDevice is a copy-paste of the devices.PollableDevice interface
// used here for mock gen only.
type PollableDevice interface {
	Poll(context.Context) (data.Values, error)
	OutputChannels(context.Context) ([]schema.Channel, error)
}
