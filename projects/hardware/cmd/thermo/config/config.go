package config

import (
	"gopkg.in/yaml.v3"

	"urus.city/projects/hardware/common/yamlconfig"
)

// Config ...
type Config struct {
	Thermo yaml.Node `yaml:"thermo"`
	GPIO   yaml.Node `yaml:"gpio"`
}

// Validate ...
func (c Config) Validate() error {
	return nil
}

// FromYAML ...
func FromYAML(filename string) (Config, error) {
	return yamlconfig.FromYAMLFile[Config](filename)
}
