//go:build linux

package gpio

import (
	"github.com/warthog618/gpiod"

	"github.com/stretchr/testify/mock"
)

var (
	_ Provider     = (*ProviderMock)(nil)
	_ Line         = (*LineMock)(nil)
	_ EventHandler = (*EventHandlerMock)(nil)
	_ IO           = (*IOMock)(nil)
)

// ProviderMock ...
type ProviderMock struct {
	mock.Mock
}

// NewProviderMock ...
func NewProviderMock() *ProviderMock {
	return &ProviderMock{}
}

// RequestLine ...
func (m *ProviderMock) RequestLine(chip string, offset int, options ...gpiod.LineReqOption) (Line, error) {
	args := m.Called(chip, offset, options)
	return args.Get(0).(Line), args.Error(1)
}

// LineMock ...
type LineMock struct {
	mock.Mock
}

// NewLineMock ...
func NewLineMock() *LineMock {
	return &LineMock{}
}

// UapiAbiVersion ...
func (m *LineMock) UapiAbiVersion() int {
	args := m.Called()
	return args.Int(0)
}

// Chip ...
func (m *LineMock) Chip() string {
	args := m.Called()
	return args.String(0)
}

// Offset ...
func (m *LineMock) Offset() int {
	args := m.Called()
	return args.Int(0)
}

// Info ...
func (m *LineMock) Info() (gpiod.LineInfo, error) {
	args := m.Called()
	return args.Get(0).(gpiod.LineInfo), args.Error(1)
}

// Value ...
func (m *LineMock) Value() (int, error) {
	args := m.Called()
	return args.Int(0), args.Error(1)
}

// SetValue ...
func (m *LineMock) SetValue(val int) error {
	args := m.Called(val)
	return args.Error(0)
}

// Close ...
func (m *LineMock) Close() error {
	args := m.Called()
	return args.Error(0)
}
