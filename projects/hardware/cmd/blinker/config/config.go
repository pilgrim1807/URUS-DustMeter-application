package config

import (
	"gopkg.in/yaml.v3"

	"urus.city/projects/hardware/common/yamlconfig"
)

// Config is the blinker config.
type Config struct {
	// BlinkerConfig is the blinker service config. For details see
	// [urus.city/projects/hardware/blinker/config/config.Config].
	BlinkerConfig yaml.Node `yaml:"blinker"`
	// GPIOConfig is the GPIO config. For details see
	// [urus.city/projects/hardware/engine/ext/config/gpio/parser.Config].
	GPIOConfig yaml.Node `yaml:"gpio"`
}

// Validate validates config.
func (c Config) Validate() error {
	return nil
}

// FromYAML creates new config from yaml file.
func FromYAML(filename string) (Config, error) {
	return yamlconfig.FromYAMLFile[Config](filename)
}
