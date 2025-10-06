package mock

import (
	"context"

	"github.com/stretchr/testify/mock"

	"urus.city/projects/hardware/sensors"
)

var _ sensors.Sensor = (*Mock)(nil)

// Mock ...
type Mock struct {
	mock.Mock
}

// New ...
func New() *Mock {
	return &Mock{}
}

// Read ...
func (m *Mock) Read(_ context.Context) ([]sensors.Reading, error) {
	args := m.Called()
	return args.Get(0).([]sensors.Reading), args.Error(1)
}
