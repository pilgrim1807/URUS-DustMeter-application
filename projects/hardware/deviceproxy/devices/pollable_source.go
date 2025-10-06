package devices

import (
	"context"
	"sync"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/engine/source"
)

type pollableSourceDevice struct {
	mux    sync.Mutex
	source source.PollableSource
}

var _ PollableDevice = (*pollableSourceDevice)(nil)

// NewPollableSourceDevice creates a new PollableDevice instance.
// This is just a wrapper for drivers implemented as source.PollableSource.
func NewPollableSourceDevice(source source.PollableSource) PollableDevice {
	return &pollableSourceDevice{
		source: source,
	}
}

func (dev *pollableSourceDevice) Poll(ctx context.Context) (data.Values, error) {
	// TODO: consider if this lock is necessary at all
	dev.mux.Lock()
	defer dev.mux.Unlock()

	return dev.source.Poll(ctx)
}

func (dev *pollableSourceDevice) OutputChannels(_ context.Context) ([]schema.Channel, error) {
	return dev.source.OutputChannels(), nil
}
