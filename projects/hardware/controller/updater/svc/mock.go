package svc

import (
	"context"

	"github.com/stretchr/testify/mock"
)

var _ Service = (*Mock)(nil)

// Mock ...
type Mock struct {
	mock.Mock
}

// NewMock ...
func NewMock() *Mock {
	return &Mock{}
}

// Run ...
func (m *Mock) Run(ctx context.Context) error {
	args := m.Called()
	return args.Error(0)
}
