package modbus

import (
	"context"

	"urus.city/projects/hardware/sensors/mock"
)

var _ Client = (*Mock)(nil)

// Mock ...
type Mock struct {
	mock.Mock
}

// NewMock ...
func NewMock() *Mock {
	return &Mock{}
}

// ReadInputStatus ...
func (m *Mock) ReadInputStatus(ctx context.Context, serverID uint8, regOffset uint16, regCount uint16) ([]byte, error) {
	args := m.Called(serverID, regOffset, regCount)
	return args.Get(0).([]byte), args.Error(1)
}

// ReadInputRegisters ...
func (m *Mock) ReadInputRegisters(ctx context.Context, serverID uint8, regOffset uint16, regCount uint16) ([]byte, error) {
	args := m.Called(serverID, regOffset, regCount)
	return args.Get(0).([]byte), args.Error(1)
}

// ReadHoldingRegisters ...
func (m *Mock) ReadHoldingRegisters(ctx context.Context, serverID uint8, regOffset uint16, regCount uint16) ([]byte, error) {
	args := m.Called(serverID, regOffset, regCount)
	return args.Get(0).([]byte), args.Error(1)
}
