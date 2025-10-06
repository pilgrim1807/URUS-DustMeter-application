package config

import (
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/wirenboard/gpio"
)

// GPIO ...
type GPIO interface {
	GetOutput(name string) (gpio.Output, error)
}

// Heater ...
type Heater interface {
	Switch(on bool) error
	IsEnabled() bool
}

// Condition ...
type Condition interface {
	Check(values *data.ImmutableData) bool
	Channel() []schema.Channel
}
