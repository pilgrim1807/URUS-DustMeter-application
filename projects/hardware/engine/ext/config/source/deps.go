package source

import (
	"context"

	ps "urus.city/projects/hardware/engine/ext/config/source/pollable_sources"
	"urus.city/projects/hardware/engine/source"
	"urus.city/projects/hardware/wirenboard/gpio"
)

// DeviceProxySourceProvider ...
type DeviceProxySourceProvider interface {
	NewSource(deviceName string) (source.PollableSource, error)
}

// GPIO ...
type GPIO interface {
	GetInput(name string) (gpio.Input, error)
	GetOutput(name string) (gpio.Output, error)
}

// ThermoClient ...
type ThermoClient interface {
	IsHeaterEnabled(ctx context.Context) (bool, error)
}

// ADCInput ...
type ADCInput interface {
	Value() (float64, error)
}

// ADCInputProvider ...
type ADCInputProvider interface {
	GetInput(name string, channel int) (ps.ADCInput, error)
}
