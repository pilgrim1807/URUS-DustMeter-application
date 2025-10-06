package command

import (
	"context"
	"io"

	"github.com/stretchr/testify/mock"
)

// RunnerMock the mock that can be used instead of real command.Runner in tests.
type RunnerMock struct {
	mock.Mock
}

var _ Runner = (*RunnerMock)(nil)

// NewRunnerMock creates new RunnerMock.
func NewRunnerMock() *RunnerMock {
	return &RunnerMock{}
}

// Run ...
func (m *RunnerMock) Run(ctx context.Context, name string, runArgs ...string) (Command, error) {
	args := m.Called(name, runArgs)
	return args.Get(0).(Command), args.Error(1)
}

// RunWithCombinedOutput ...
func (m *RunnerMock) RunWithCombinedOutput(ctx context.Context, name string, runArgs ...string) ([]byte, error) {
	args := m.Called(name, runArgs)
	return args.Get(0).([]byte), args.Error(1)
}

// CommandMock the mock that can be used instead of running a real binary in tests.
type CommandMock struct {
	mock.Mock
}

var _ Command = (*CommandMock)(nil)

// NewCommandMock creates new CommandMock.
func NewCommandMock() *CommandMock {
	return &CommandMock{}
}

// Wait ...
func (m *CommandMock) Wait() error {
	args := m.Called()
	return args.Error(0)
}

// Stop ...
func (m *CommandMock) Stop() error {
	args := m.Called()
	return args.Error(0)
}

// Kill ...
func (m *CommandMock) Kill() error {
	args := m.Called()
	return args.Error(0)
}

// Stdin ...
func (m *CommandMock) Stdin() io.WriteCloser {
	args := m.Called()
	return args.Get(0).(io.WriteCloser)
}

// Stdout ...
func (m *CommandMock) Stdout() io.ReadCloser {
	args := m.Called()
	return args.Get(0).(io.ReadCloser)
}

// Stderr ...
func (m *CommandMock) Stderr() io.ReadCloser {
	args := m.Called()
	return args.Get(0).(io.ReadCloser)
}
