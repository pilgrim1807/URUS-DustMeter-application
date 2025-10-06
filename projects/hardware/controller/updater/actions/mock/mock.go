package mock

import (
	"context"

	"github.com/stretchr/testify/mock"
	"urus.city/projects/hardware/controller/updater/actions"
)

var _ actions.Action = (*Mock)(nil)

// Mock ...
type Mock struct {
	mock.Mock
}

// New create a new mock instance
func New() *Mock {
	return &Mock{}
}

// Name ...
func (m *Mock) Name() string {
	args := m.Called()
	return args.String(0)
}

// Description ...
func (m *Mock) Description() string {
	args := m.Called()
	return args.String(0)
}

// Execute ...
func (m *Mock) Execute(ctx context.Context) error {
	args := m.Called()
	return args.Error(0)
}
