package pollable_sources

import (
	"context"
	"io"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/engine/source"
	"urus.city/projects/hardware/wirenboard/gpio"
)

// DeviceProxySourceProvider ...
type DeviceProxySourceProvider interface {
	NewSource(deviceName string) (source.PollableSource, error)
}

// PollableSource ...
type PollableSource interface {
	Poll(context.Context) (data.Values, error)
	OutputChannels() []schema.Channel
}

// GPIO ...
type GPIO interface {
	GetInput(name string) (gpio.Input, error)
	GetOutput(name string) (gpio.Output, error)
}

// ReadWriter used only for mocks in tests.
type ReadWriter interface {
	Read(p []byte) (n int, err error)
	Write(p []byte) (n int, err error)
}

// HIDRawDevice used only for mocks in tests.
type HIDRawDevice interface {
	ReadWriter
	Transaction(func(io.ReadWriter) error) error
}
