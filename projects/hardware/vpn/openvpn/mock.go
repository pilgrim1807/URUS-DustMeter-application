package openvpn

import (
	"context"

	"urus.city/projects/hardware/senders/mock"
)

// ClientMock ...
type ClientMock struct {
	mock.Mock
}

var _ Client = (*ClientMock)(nil)

// NewClientMock ...
func NewClientMock() *ClientMock {
	return &ClientMock{}
}

// Connect ...
func (m *ClientMock) Connect(_ context.Context) (Connection, error) {
	args := m.Called()
	return args.Get(0).(Connection), args.Error(1)
}

// ConnectionMock ...
type ConnectionMock struct {
	mock.Mock
}

var _ Connection = (*ConnectionMock)(nil)

// NewConnectionMock ...
func NewConnectionMock() *ConnectionMock {
	return &ConnectionMock{}
}

// Close ...
func (m *ConnectionMock) Close() error {
	args := m.Called()
	return args.Error(0)
}

// State ...
func (m *ConnectionMock) State(_ context.Context) (string, error) {
	args := m.Called()
	return args.String(0), args.Error(1)
}
