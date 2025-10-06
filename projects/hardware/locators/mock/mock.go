package mock

import (
	"context"

	"github.com/stretchr/testify/mock"

	"urus.city/projects/hardware/locators"
)

var _ locators.Locator = (*Mock)(nil)

// Mock ...
type Mock struct {
	mock.Mock
}

// New ...
func New() *Mock {
	return &Mock{}
}

// Locate ...
func (m *Mock) Locate(context.Context) (*locators.LocationInfo, error) {
	args := m.Called()
	return args.Get(0).(*locators.LocationInfo), args.Error(1)
}
