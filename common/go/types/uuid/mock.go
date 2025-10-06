package uuid

import (
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
)

// Mock ...
type Mock struct {
	mock.Mock
}

// NewMock ...
func NewMock() *Mock {
	return &Mock{}
}

// NewV4 ...
func (m *Mock) NewV4() uuid.UUID {
	args := m.Called()
	return args.Get(0).(uuid.UUID)
}
