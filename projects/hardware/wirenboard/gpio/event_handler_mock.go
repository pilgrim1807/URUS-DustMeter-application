package gpio

import (
	"context"

	"github.com/stretchr/testify/mock"
)

// EventHandlerMock ...
type EventHandlerMock struct {
	mock.Mock
}

// NewEventHandlerMock ...
func NewEventHandlerMock() *EventHandlerMock {
	return &EventHandlerMock{}
}

// Wait ...
func (m *EventHandlerMock) Wait(ctx context.Context) (int, error) {
	args := m.Called()
	return args.Int(0), args.Error(1)
}
