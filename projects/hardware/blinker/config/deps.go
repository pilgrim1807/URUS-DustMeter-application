package config

import (
	"urus.city/projects/hardware/wirenboard/gpio"
)

// GPIO ...
type GPIO interface {
	GetOutput(name string) (gpio.Output, error)
}
