// Package command provides wrapper around exec.Cmd which aimed to simplify running
// of command line tools that must be controlled by the launching process.
// It removes common boiler plate around setting up communications via stdio,
// signal handling etc.
// Plus it gives a way to simplify testing by providing mocks that can be used instead
// of launching real binaries and removes all the complications that come with it.
package command

import (
	"context"
	"io"
	"os"
	"os/exec"

	"github.com/pkg/errors"
	"golang.org/x/sync/errgroup"
)

// Command is a wrapper around exec.Cmd with some extra bells and whistles.
type Command interface {
	// Wait waits for command to finish execution and releases any resources associated with the Command.
	Wait() error
	// Sends stop signal (usually SIGTERM) to the running process.
	// Then calls Wait() to release any resources associated with the Command.
	Stop() error
	// Sends SIGKILL to the running process then calls Wait to
	// release any resources associated with the Command.
	Kill() error

	// Stdout returns a pipe that was connected to the command's standard output if
	// requested by using option WithStdoutPipe.
	// Returns nil if command was created without WithStdoutPipe option.
	Stdout() io.ReadCloser
	// Stderr returns a pipe that was connected to the command's standard error if
	// requested by using option WithStderrPipe.
	// Returns nil if command was created without WithStderrPipe option.
	Stderr() io.ReadCloser
	// Stdin returns a pipe that was connected to the command's standard input if
	// requested by using option WithStdinPipe.
	// Returns nil if command was created without WithStdinPipe option.
	Stdin() io.WriteCloser
}

type cmdFactoryFn = func(ctx context.Context, name string, args ...string) *exec.Cmd

// Runner is used to run binaries.
type Runner interface {
	// Run runs the binary. Setup signal handling and stdio pipes if needed then returns a
	// Command that can be used to control the running process.
	// It is caller responsibility to make sure that resources associated with
	// runnig process are freed by calling one of Stop, Wait or Kill methods on
	// the command.
	Run(ctx context.Context, name string, args ...string) (Command, error)
	// RunWithCombinedOutput runs the binary and returns its combined standard output and standard error.
	// This is basically a shortcut around running exec.Command to create the exec.Cmd and then call
	// CombinedOutput on it.
	RunWithCombinedOutput(ctx context.Context, name string, args ...string) ([]byte, error)
}

type cmdRunner struct {
	exec       cmdFactoryFn
	stopSignal os.Signal

	stdoutPipe bool
	stdinPipe  bool
	stderrPipe bool
}

// New creates a new command runner.
func New(opts ...Option) Runner {
	return newWithCmdFactoryFn(exec.CommandContext, opts...)
}

func newWithCmdFactoryFn(cf cmdFactoryFn, opts ...Option) Runner {
	o := newOptions(opts...)

	return &cmdRunner{
		exec:       cf,
		stopSignal: o.stopSignal,
		stdoutPipe: o.stdoutPipe,
		stderrPipe: o.stderrPipe,
		stdinPipe:  o.stdinPipe,
	}
}

func (r *cmdRunner) Run(ctx context.Context, name string, args ...string) (Command, error) {
	var (
		err error

		stdout io.ReadCloser
		stderr io.ReadCloser
		stdin  io.WriteCloser
	)

	cmd := r.exec(ctx, name, args...)

	if r.stdoutPipe {
		stdout, err = cmd.StdoutPipe()
		if err != nil {
			return nil, errors.Wrap(err, "failed to create stdout pipe")
		}
	}

	if r.stderrPipe {
		stderr, err = cmd.StderrPipe()
		if err != nil {
			return nil, errors.Wrap(err, "failed to create stdout pipe")
		}
	}

	if r.stdinPipe {
		stdin, err = cmd.StdinPipe()
		if err != nil {
			return nil, errors.Wrap(err, "failed to create stdout pipe")
		}
	}

	grp, errCtx := errgroup.WithContext(ctx)
	done := make(chan struct{})
	stop := make(chan struct{})
	kill := make(chan struct{})

	err = cmd.Start()
	if err != nil {
		return nil, err
	}

	grp.Go(func() error {
		select {
		case <-done:
		case <-stop:
		case <-kill:
		case <-errCtx.Done():
		}
		return errors.Wrap(cmd.Wait(), "command exited with error")
	})

	grp.Go(func() error {
		select {
		case <-done:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		case <-stop:
			return errors.Wrap(cmd.Process.Signal(r.stopSignal), "failed to send stop signal to process")
		case <-kill:
			return errors.Wrap(cmd.Process.Kill(), "failed to send kill signal to process")
		}
	})

	return &command{
		grp: grp,

		done: done,
		stop: stop,
		kill: kill,

		stdout: stdout,
		stderr: stderr,
		stdin:  stdin,
	}, nil
}

func (r *cmdRunner) RunWithCombinedOutput(ctx context.Context, name string, args ...string) ([]byte, error) {
	cmd := r.exec(ctx, name, args...)
	return cmd.CombinedOutput()
}

type command struct {
	grp *errgroup.Group

	stdout io.ReadCloser
	stderr io.ReadCloser
	stdin  io.WriteCloser

	done chan struct{}
	stop chan struct{}
	kill chan struct{}
}

var _ Command = (*command)(nil)

func (c *command) Stdout() io.ReadCloser {
	return c.stdout
}

func (c *command) Stderr() io.ReadCloser {
	return c.stderr
}

func (c *command) Stdin() io.WriteCloser {
	return c.stdin
}

func (c *command) Wait() error {
	close(c.done)
	return c.grp.Wait()
}

func (c *command) Stop() error {
	close(c.stop)
	return c.grp.Wait()
}

func (c *command) Kill() error {
	close(c.kill)
	return c.grp.Wait()
}
