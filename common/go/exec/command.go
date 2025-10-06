package exec

import (
	"context"
	"io"
	"os"
	"os/exec"
)

// Command is a thin wrapper around exec.Command to get rid of magic in tests
type Command interface {
	SetEnvironment(env []string)
	GetEnvironment() []string

	SetStdin(r io.Reader)
	SetStdout(w io.Writer)
	SetStderr(w io.Writer)

	GetStdinPipe() (io.WriteCloser, error)
	GetStdoutPipe() (io.ReadCloser, error)
	GetStderrPipe() (io.ReadCloser, error)

	CombinedOutput() ([]byte, error)
	Output() ([]byte, error)
	Run() error
	Start() error

	Wait() error

	GetProcessState() *os.ProcessState
}

// NewCommandFn ...
type NewCommandFn func(ctx context.Context, name string, args ...string) Command

type command struct {
	cmd *exec.Cmd
}

// NewCommand creates new command instance
func NewCommand(ctx context.Context, name string, args ...string) Command {
	return &command{
		cmd: exec.CommandContext(ctx, name, args...),
	}
}

// SetEnvironment sets environment variables for command
func (c *command) SetEnvironment(env []string) {
	c.cmd.Env = env
}

// GetEnvironment returns array of command's environment variables
func (c *command) GetEnvironment() []string {
	return c.cmd.Env
}

// SetSdtin sets stdin redirection for commnad
func (c *command) SetStdin(r io.Reader) {
	c.cmd.Stdin = r
}

// SetStdout sets stdout redirection for command
func (c *command) SetStdout(w io.Writer) {
	c.cmd.Stdout = w
}

// SetStderr sets stderr redirection for command
func (c *command) SetStderr(w io.Writer) {
	c.cmd.Stderr = w
}

// GetStdinPipe returns a pipe that will be connected to the command's standard input when
// the command starts.
func (c *command) GetStdinPipe() (io.WriteCloser, error) {
	return c.cmd.StdinPipe()
}

// StdoutPipe returns a pipe that will be connected to the command's standard output when
// the command starts.
func (c *command) GetStdoutPipe() (io.ReadCloser, error) {
	return c.cmd.StdoutPipe()
}

// StderrPipe returns a pipe that will be connected to the command's standard error when
// the command starts.
func (c *command) GetStderrPipe() (io.ReadCloser, error) {
	return c.cmd.StderrPipe()
}

// CombinedOutput runs the command and returns its combined standard output and standard error.
func (c *command) CombinedOutput() ([]byte, error) {
	return c.cmd.CombinedOutput()
}

// Output runs the command and returns its standard output.
// Any returned error will usually be of type *os.ExitError.
// If Stderr was nil, Output populates ExitError.Stderr.
func (c *command) Output() ([]byte, error) {
	return c.cmd.Output()
}

// Run starts the specified command and waits for it to complete.
// The returned error is nil if the command runs, has no problems copying stdin, stdout, and stderr,
// and exits with a zero exit status.
func (c *command) Run() error {
	return c.cmd.Run()
}

// Start starts the specified command but does not wait for it to complete.
// After a successful call to Start the Wait method must be called in order to release associated
// system resources.
func (c *command) Start() error {
	return c.cmd.Start()
}

// Wait waits for the command to exit and waits for any copying to stdin or copying from
// stdout or stderr to complete.
// The command must have been started by Start.
// The returned error is nil if the command runs, has no problems copying stdin, stdout, and stderr,
// and exits with a zero exit status.
func (c *command) Wait() error {
	return c.cmd.Wait()
}

// GetProcessState contains information about an exited process, available after a call to Wait or Run.
func (c *command) GetProcessState() *os.ProcessState {
	return c.cmd.ProcessState
}
