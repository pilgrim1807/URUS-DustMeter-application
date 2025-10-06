package pollable_sources

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"

	"urus.city/projects/hardware/engine/config/parsed"
	"urus.city/projects/hardware/engine/source"
)

// ProxyDeviceConfig is the config for the ProxyDeviceSource.
type ProxyDeviceConfig struct {
	// DeviceName is the name of a device owned by the proxy.
	// Required.
	DeviceName string `yaml:"device_name" json:"device_name"`
}

// Validate ...
func (c ProxyDeviceConfig) Validate() error {
	return validation.ValidateStruct(
		&c,
		validation.Field(&c.DeviceName, validation.Required),
	)
}

// NewDeviceProxySourceFactoryFn creates factory function for DeviceProxy pollable source.
func NewDeviceProxySourceFactoryFn(provider DeviceProxySourceProvider) FactoryFn[ProxyDeviceConfig, parsed.Unit, source.PollableSource] {
	return func(opts ProxyDeviceConfig) parsed.Value[parsed.Unit, source.PollableSource] {
		return parsed.Ok(
			func(parsed.Unit) (source.PollableSource, error) {
				return provider.NewSource(opts.DeviceName)
			},
		)
	}
}
