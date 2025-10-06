package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestConfig(t *testing.T) {
	r := require.New(t)

	cfg, err := FromYAML("example_config.yaml")
	r.NoError(err)

	r.NotEmpty(cfg.BlinkerConfig, "blinker config")
	r.NotEmpty(cfg.GPIOConfig, "gpio config")
}
