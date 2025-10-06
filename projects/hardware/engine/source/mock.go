package source

import (
	"context"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/senders/mock"
)

// Mock ...
type Mock struct {
	mock.Mock
}

var _ PollableSource = (*Mock)(nil)

// NewMock ...
func NewMock() *Mock {
	return &Mock{}
}

// Poll ...
func (m *Mock) Poll(context.Context) (data.Values, error) {
	args := m.Called()
	return args.Get(0).(data.Values), args.Error(1)
}

// OutputChannels ...
func (m *Mock) OutputChannels() []schema.Channel {
	args := m.Called()
	return args.Get(0).([]schema.Channel)
}
