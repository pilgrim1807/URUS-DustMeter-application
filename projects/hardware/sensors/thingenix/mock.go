package thingenix

import (
	"context"

	"urus.city/projects/hardware/sensors/mock"
)

// TransactionMock ...
type TransactionMock struct {
	mock.Mock
}

// NewTransactionMock ...
func NewTransactionMock() *TransactionMock {
	return &TransactionMock{}
}

// ReadResponse ...
func (m *TransactionMock) ReadResponse(ctx context.Context, lenResponse int) ([]byte, error) {
	args := m.Called(lenResponse)
	return args.Get(0).([]byte), args.Error(1)
}

// WriteRequest ...
func (m *TransactionMock) WriteRequest(ctx context.Context, request []byte) error {
	args := m.Called(request)
	return args.Error(0)
}
