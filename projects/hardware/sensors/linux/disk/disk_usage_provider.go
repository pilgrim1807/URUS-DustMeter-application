package disk

import (
	"context"

	"github.com/shirou/gopsutil/v3/disk"
)

type diskUsageProvider interface {
	Partitions(bool) ([]disk.PartitionStat, error)
	UsageWithContext(ctx context.Context, path string) (*disk.UsageStat, error)
}

type provider struct {
}

var _ diskUsageProvider = (*provider)(nil)

// Partitions ...
func (p *provider) Partitions(all bool) ([]disk.PartitionStat, error) {
	return disk.Partitions(all)
}

// UsageWithContext ...
func (p *provider) UsageWithContext(ctx context.Context, path string) (*disk.UsageStat, error) {
	return disk.UsageWithContext(ctx, path)
}
