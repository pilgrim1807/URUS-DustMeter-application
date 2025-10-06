package source

import (
	ps "urus.city/projects/hardware/engine/ext/config/source/pollable_sources"
	"urus.city/projects/hardware/sensors/linux/cpu"
)

type pollableSourceFactoryOptions struct {
	deviceProxySourceProvider DeviceProxySourceProvider
	thermoClient              ThermoClient
	adcInputProvider          ps.ADCInputProvider
	cpuStatsProvider          cpu.StatsProvider
}

func newPollableSourceFactoryOptions(options ...PollableSourceFactoryOption) *pollableSourceFactoryOptions {
	opts := &pollableSourceFactoryOptions{}
	for _, o := range options {
		o(opts)
	}
	return opts
}

// PollableSourceFactoryOption ...
type PollableSourceFactoryOption func(*pollableSourceFactoryOptions)

// WithDeviceProxySourceProvider enables device proxy sources (kind='proxy') in
// the factory if prov is not nil.
func WithDeviceProxySourceProvider(prov DeviceProxySourceProvider) PollableSourceFactoryOption {
	return func(opts *pollableSourceFactoryOptions) {
		opts.deviceProxySourceProvider = prov
	}
}

// WithThermoClient enables thermo service source in the factory if client is not nil.
func WithThermoClient(client ThermoClient) PollableSourceFactoryOption {
	return func(opts *pollableSourceFactoryOptions) {
		opts.thermoClient = client
	}
}

// WithADCInputProvider enables the sources using adc inputs in the factory if provider is not nil.
func WithADCInputProvider(provider ps.ADCInputProvider) PollableSourceFactoryOption {
	return func(opts *pollableSourceFactoryOptions) {
		opts.adcInputProvider = provider
	}
}

// WithCPUStatsProvider enables the cpu stats source if provider is not nil.
func WithCPUStatsProvider(provider cpu.StatsProvider) PollableSourceFactoryOption {
	return func(opts *pollableSourceFactoryOptions) {
		opts.cpuStatsProvider = provider
	}
}
