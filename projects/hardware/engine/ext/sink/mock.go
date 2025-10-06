package sink

import (
	"context"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/processor"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/senders/mock"
)

// Mock ...
type Mock struct {
	mock.Mock
}

var _ processor.Sink = (*Mock)(nil)

// NewMock ...
func NewMock() *Mock {
	return &Mock{}
}

// CheckSchema ...
func (m *Mock) CheckSchema(inputSchema []schema.ChannelWithSyncGroups) error {
	args := m.Called(inputSchema)
	return args.Error(0)
}

// Process ...
func (m *Mock) Process(_ context.Context, d *data.ImmutableData) error {
	args := m.Called(d)
	return args.Error(0)
}
