package delayed

import (
	"context"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

// PollableSource ...
type PollableSource interface {
	Poll(ctx context.Context) (data.Values, error)
	OutputChannels() []schema.Channel
}
