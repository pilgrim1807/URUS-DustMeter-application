package serial

import (
	"io"

	"github.com/stretchr/testify/mock"
)

var _ io.ReadWriter = (*TransactionReadWriterMock)(nil)

// TransactionReadWriterMock ...
type TransactionReadWriterMock struct {
	mock.Mock
}

// NewTransactionReadWriterMock ...
func NewTransactionReadWriterMock() *TransactionReadWriterMock {
	return &TransactionReadWriterMock{}
}

// Read ...
func (m *TransactionReadWriterMock) Read(buf []byte) (int, error) {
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
func (m *TransactionReadWriterMock) Write(buf []byte) (int, error) {
	args := m.Called(buf)
	return len(buf), args.Error(0)
}
