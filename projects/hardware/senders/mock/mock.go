package mock

import (
	"context"
	"time"

	"github.com/stretchr/testify/mock"

	"urus.city/projects/hardware/locators"
	"urus.city/projects/hardware/senders"
	"urus.city/projects/hardware/sensors"
)

var _ senders.Sender = (*Mock)(nil)

// Mock ...
type Mock struct {
	mock.Mock
}

// New ...
func New() *Mock {
	return &Mock{}
}

// Send ...
func (m *Mock) Send(_ context.Context, ts time.Time, li *locators.LocationInfo, rds []sensors.Reading) error {
	args := m.Called(ts, li, rds)
	return args.Error(0)
}
