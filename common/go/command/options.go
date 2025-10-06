package command

import "os"

// Options ...
type Options struct {
	stopSignal os.Signal
	stdoutPipe bool
	stdinPipe  bool
	stderrPipe bool
}

// Option ...
type Option = func(o *Options)

func newOptions(opts ...Option) Options {
	o := Options{
		stopSignal: os.Interrupt,
	}

	for _, op := range opts {
		op(&o)
	}

	return o
}

// WithStdoutPipe create a pipe connected to command's stdout.
func WithStdoutPipe() Option {
	return func(o *Options) {
		o.stdoutPipe = true
	}
}

// WithStderrPipe create a pipe connected to command's stderr.
func WithStderrPipe() Option {
	return func(o *Options) {
		o.stderrPipe = true
	}
}

// WithStdinPipe create a pipe connected to command's stdin.
func WithStdinPipe() Option {
	return func(o *Options) {
		o.stdinPipe = true
	}
}

// WithStopSignal allows to set alternative signal to send to running process to stop it.
func WithStopSignal(s os.Signal) Option {
	return func(o *Options) {
		o.stopSignal = s
	}
}
