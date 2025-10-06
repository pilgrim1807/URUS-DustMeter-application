package config

import (
	"urus.city/projects/hardware/engine/config"
)

// Config is the device proxy service config.
type Config struct {
	// PollableDevices is a list of pollable device configs.
	// Now it's just the good old pollable sources config (see Engine).
	PollableDevices []config.WYN[config.PollableSourceConfig] `yaml:"pollable_devices"`
}

// Validate validates the config.
func (c Config) Validate() error {
	return nil
}
