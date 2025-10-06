package serial

import (
	"io"

	"github.com/stretchr/testify/mock"
)

var _ io.ReadWriteCloser = (*serialBackendMock)(nil)

type serialBackendMock struct {
	mock.Mock
}

func newSerialBackendMock() *serialBackendMock {
	return &serialBackendMock{}
}

func (m *serialBackendMock) Read(p []byte) (int, error) {
	args := m.Called()
	data := args.Get(0).([]byte)

	err := args.Error(1)
	if err != nil {
		return 0, err
	}

	copy(p, data)

	return len(data), err
}

func (m *serialBackendMock) Write(p []byte) (n int, err error) {
	args := m.Called(p)
	return args.Get(0).(int), args.Error(1)
}

func (m *serialBackendMock) Close() error {
	args := m.Called()
	return args.Error(0)
}
