package config

import (
	"gopkg.in/yaml.v3"

	"urus.city/projects/hardware/common/yamlconfig"
)

// Config is the device proxy config.
type Config struct {
	// ProxyConfig is the device proxy service config. For details see
	// [urus.city/projects/hardware/deviceproxy/config/config.Config].
	ProxyConfig yaml.Node `yaml:"proxy"`
	// PortsConfig is the serial ports config. For details see
	// [urus.city/projects/hardware/engine/ext/config/serial/parser.Config].
	PortsConfig yaml.Node `yaml:"serial_ports"`
	// GPIOConfig is the gpio config. For detauls see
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
