package serial

import (
	"context"

	"github.com/stretchr/testify/mock"
)

var _ Serial = (*Mock)(nil)

// Mock ...
type Mock struct {
	mock.Mock
}

// NewMock ...
func NewMock() *Mock {
	return &Mock{}
}

// Read ...
func (m *Mock) Read(_ context.Context, buf []byte) (int, error) {
	args := m.Called()
	data := args.Get(0).([]byte)

	err := args.Error(1)
	if err != nil {
		return 0, err
	}

	copy(buf, data)

	return len(data), err
}

// Write ...
func (m *Mock) Write(_ context.Context, buf []byte) (int, error) {
	args := m.Called(buf)
	return len(buf), args.Error(0)
}

// Transaction ...
func (m *Mock) Transaction(_ context.Context, fn TransactionFunc) error {
	args := m.Called()
	rwm := args.Get(0).(*TransactionReadWriterMock)

	return fn(rwm)
}
