package pollable_sources

import (
	"urus.city/projects/hardware/engine/config/parsed"
	"urus.city/projects/hardware/engine/source"
	"urus.city/projects/hardware/sensors/linux/cpu"
)

// LinuxCPUStatsSourceConfig is the configuration for linux cpu stats source
type LinuxCPUStatsSourceConfig struct{}

// Validate ...
func (c LinuxCPUStatsSourceConfig) Validate() error {
	return nil
}

// NewLinuxCPUStatsSourceFactoryFn creates factory function for linux cpu stats pollable source.
func NewLinuxCPUStatsSourceFactoryFn(
	provider cpu.StatsProvider,
	creatorFn func(cpu.StatsProvider) (source.PollableSource, error),
) FactoryFn[LinuxCPUStatsSourceConfig, parsed.Unit, source.PollableSource] {
	return func(cfg LinuxCPUStatsSourceConfig) parsed.Value[parsed.Unit, source.PollableSource] {
		return parsed.Ok(
			func(parsed.Unit) (source.PollableSource, error) {
				return creatorFn(provider)
			},
		)
	}
}
