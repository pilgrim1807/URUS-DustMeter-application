package exec

import (
	"io"
	"os"

	"github.com/stretchr/testify/mock"
)

var _ Command = (*Mock)(nil)

// Mock ...
type Mock struct {
	mock.Mock
}

// NewMock ...
func NewMock() *Mock {
	return &Mock{}
}

// SetEnvironment ...
func (m *Mock) SetEnvironment(env []string) {
	m.Called(env)
}

// GetEnvironment ...
func (m *Mock) GetEnvironment() []string {
	args := m.Called()
	return args.Get(0).([]string)
}

// SetStdin ...
func (m *Mock) SetStdin(r io.Reader) {
	m.Called(r)
}

// SetStdout ...
func (m *Mock) SetStdout(w io.Writer) {
	m.Called(w)
}

// SetStderr ...
func (m *Mock) SetStderr(w io.Writer) {
	m.Called(w)
}

// GetStdinPipe ...
func (m *Mock) GetStdinPipe() (io.WriteCloser, error) {
	args := m.Called()
	return args.Get(0).(io.WriteCloser), args.Error(1)
}

// GetStdoutPipe ...
func (m *Mock) GetStdoutPipe() (io.ReadCloser, error) {
	args := m.Called()
	return args.Get(0).(io.ReadCloser), args.Error(1)
}

// GetStderrPipe ...
func (m *Mock) GetStderrPipe() (io.ReadCloser, error) {
	args := m.Called()
	return args.Get(0).(io.ReadCloser), args.Error(1)
}

// CombinedOutput ...
func (m *Mock) CombinedOutput() ([]byte, error) {
	args := m.Called()
	return args.Get(0).([]byte), args.Error(1)
}

// Output ...
func (m *Mock) Output() ([]byte, error) {
	args := m.Called()
	return args.Get(0).([]byte), args.Error(1)
}

// Run ...
func (m *Mock) Run() error {
	args := m.Called()
	return args.Error(0)
}

// Start ...
func (m *Mock) Start() error {
	args := m.Called()
	return args.Error(0)
}

// Wait ...
func (m *Mock) Wait() error {
	args := m.Called()
	return args.Error(0)
}

// GetProcessState ...
func (m *Mock) GetProcessState() *os.ProcessState {
	args := m.Called()
	return args.Get(0).(*os.ProcessState)
}
