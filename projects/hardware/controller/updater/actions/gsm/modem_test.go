package gsm

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestSendATCommand(t *testing.T) {
	r := require.New(t)

	ioM := &ioMock{}
	ctx := context.Background()

	// full read
	ioM.On("Write", []byte("AT\r\n")).Return(4, nil).Once()
	ioM.On("Read").Return([]byte("AT\r\nOK\r\n"), nil).Once()

	resp, err := SendATCommand(ctx, ioM, []byte("AT\r\n"), 8)
	r.NoError(err)
	r.Equal([]byte("AT\r\nOK\r\n"), resp)

	// partial read with multiple requests
	ioM.On("Write", []byte("AT\r\n")).Return(4, nil).Once()
	ioM.On("Read").Return([]byte("AT\r\n"), nil).Once()
	ioM.On("Read").Return([]byte("OK\r\n"), nil).Once()

	resp, err = SendATCommand(ctx, ioM, []byte("AT\r\n"), 8)
	r.NoError(err)
	r.Equal([]byte("AT\r\nOK\r\n"), resp)

	// response longer then expected
	ioM.On("Write", []byte("AT\r\n")).Return(4, nil).Once()
	ioM.On("Read").Return([]byte("UNEXPECTED STUFF\r\nAT\r\nOK\r\n"), nil).Once()

	resp, err = SendATCommand(ctx, ioM, []byte("AT\r\n"), 8)
	r.NoError(err)
	r.Equal([]byte("UNEXPECTED STUFF\r\nAT\r\nOK\r\n"), resp)

	// read timeout
	ctx, cancel := context.WithTimeout(ctx, 10*time.Millisecond)
	defer cancel()

	ioM.On("Write", []byte("AT\r\n")).Return(4, nil).Once()
	ioM.On("Read").
		WaitUntil(time.After(20*time.Millisecond)).
		Return([]byte{}, nil).Once()
	_, err = SendATCommand(ctx, ioM, []byte("AT\r\n"), 8)
	r.ErrorContains(err, "context canceled while reading AT command response")
}

type ioMock struct {
	mock.Mock
}

func (m *ioMock) Read(p []byte) (n int, err error) {
	args := m.Called()
	data := args.Get(0).([]byte)
	n = copy(p, data)

	return n, args.Error(1)
}

func (m *ioMock) Write(p []byte) (n int, err error) {
	args := m.Called(p)

	return args.Int(0), args.Error(1)
}
