package devices

import (
	"context"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

// PollableSource is a passive source. Passive means it needs to be polled.
// And it knows about its output channels.
type PollableSource interface {
	Poll(context.Context) (data.Values, error)
	OutputChannels() []schema.Channel
}
