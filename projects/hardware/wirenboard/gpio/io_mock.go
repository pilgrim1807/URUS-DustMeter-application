package gpio

import (
	"github.com/stretchr/testify/mock"
)

// IOMock ...
type IOMock struct {
	mock.Mock
}

// NewIOMock ...
func NewIOMock() *IOMock {
	return &IOMock{}
}

// Read ...
func (m *IOMock) Read() (bool, error) {
	args := m.Called()
	return args.Bool(0), args.Error(1)
}

// Write ...
func (m *IOMock) Write(state bool) error {
	args := m.Called(state)
	return args.Error(0)
}
