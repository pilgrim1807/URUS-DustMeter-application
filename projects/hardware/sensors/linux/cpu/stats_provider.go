package cpu

import (
	"context"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/load"
)

// StatsProvider is a thin wrapper around gopsutils.
type StatsProvider interface {
	CPUCount(logical bool) (int, error)
	CPUPercentWithContext(ctx context.Context, interval time.Duration, percpu bool) ([]float64, error)
	LoadAvgWithContext(ctx context.Context) (*load.AvgStat, error)
	UptimeWithContext(ctx context.Context) (uint64, error)
}

type statsProvider struct{}

// NewStatsProvider ...
func NewStatsProvider() StatsProvider {
	return &statsProvider{}
}

func (p *statsProvider) CPUCount(logical bool) (int, error) {
	return cpu.Counts(logical)
}

func (p *statsProvider) CPUPercentWithContext(ctx context.Context, interval time.Duration, percpu bool) ([]float64, error) {
	return cpu.PercentWithContext(ctx, interval, percpu)
}

func (p *statsProvider) LoadAvgWithContext(ctx context.Context) (*load.AvgStat, error) {
	return load.AvgWithContext(ctx)
}

func (p *statsProvider) UptimeWithContext(ctx context.Context) (uint64, error) {
	return host.UptimeWithContext(ctx)
}
