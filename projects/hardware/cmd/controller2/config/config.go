package config

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"gopkg.in/yaml.v3"

	"urus.city/projects/hardware/common/yamlconfig"
)

// Config is a controller config
type Config struct {
	// RunnerConfig is the runner config. For details details see
	// [urus.city/projects/hardware/engine/config.Config].
	RunnerConfig yaml.Node `yaml:"runner"`
	// PortsConfig is the serial ports config. For details details see
	// [urus.city/projects/hardware/engine/ext/config/serial/parser.Config].
	PortsConfig yaml.Node `yaml:"serial_ports"`
	// PullAPIToken is used by the Pull API server to auth API requests.
	// It's a plain text static token. Required.
	PullAPIToken string `yaml:"pull_api_token" json:"pull_api_token"`
	// PullAPIHTTPS is used to enable Pull API server over HTTPS.
	PullAPIHTTPS bool `yaml:"pull_api_https" json:"pull_api_https"`
	// GPIOConfig is the gpio config. For detauls see
	// [urus.city/projects/hardware/engine/ext/config/gpio/parser.Config].
	GPIOConfig yaml.Node `yaml:"gpio"`
}

// Validate validates config.
func (c Config) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.PullAPIToken, validation.Required),
	)
}

// FromYAML creates new config from yaml file.
func FromYAML(filename string) (Config, error) {
	return yamlconfig.FromYAMLFile[Config](filename)
}
