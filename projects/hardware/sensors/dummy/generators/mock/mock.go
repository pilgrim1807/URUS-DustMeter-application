package mock

import (
	"context"

	"github.com/stretchr/testify/mock"
)

// Mock ...
type Mock struct {
	mock.Mock
}

// New ...
func New() *Mock {
	return &Mock{}
}

// Generate ...
func (m *Mock) Generate(context.Context) (float64, error) {
	args := m.Called()
	return args.Get(0).(float64), args.Error(1)
}
