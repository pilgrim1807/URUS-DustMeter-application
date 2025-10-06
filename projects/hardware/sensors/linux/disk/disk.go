package disk

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/pkg/errors"
	"github.com/shirou/gopsutil/v3/disk"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/engine/source"
)

var _ source.PollableSource = (*diskStat)(nil)

type diskStat struct {
	partitions []disk.PartitionStat
	provider   diskUsageProvider
}

// New ...
func New() (source.PollableSource, error) {
	return newWithProvider(&provider{})
}

func newWithProvider(provider diskUsageProvider) (source.PollableSource, error) {
	partitions, err := provider.Partitions(false)
	if err != nil {
		return nil, errors.Wrap(err, "get partitions")
	}

	return &diskStat{
		partitions: partitions,
		provider:   provider,
	}, nil
}

func (s *diskStat) Poll(ctx context.Context) (data.Values, error) {
	rds := data.Values{}

	for _, partition := range s.partitions {
		ds, err := s.provider.UsageWithContext(ctx, partition.Mountpoint)
		if err != nil {
			return nil, err
		}

		pathSanitized := sanitizeFilePath(partition.Mountpoint)

		log.Println(ds)
		rds[fmt.Sprintf("inodes_total_%s", pathSanitized)] = float64(ds.InodesTotal)
		rds[fmt.Sprintf("inodes_used_%s", pathSanitized)] = float64(ds.InodesUsed)
		rds[fmt.Sprintf("space_total_%s", pathSanitized)] = float64(ds.Total)
		rds[fmt.Sprintf("space_used_%s", pathSanitized)] = float64(ds.Used)
		rds[fmt.Sprintf("space_used_percent_%s", pathSanitized)] = float64(ds.UsedPercent)
	}

	return rds, nil
}

func (s *diskStat) OutputChannels() []schema.Channel {
	var channels []schema.Channel

	for _, partition := range s.partitions {
		pathSanitized := sanitizeFilePath(partition.Mountpoint)

		channels = append(channels,
			fmt.Sprintf("inodes_total_%s", pathSanitized),
			fmt.Sprintf("inodes_used_%s", pathSanitized),
			fmt.Sprintf("space_total_%s", pathSanitized),
			fmt.Sprintf("space_used_%s", pathSanitized),
			fmt.Sprintf("space_used_percent_%s", pathSanitized),
		)
	}

	return channels
}

func sanitizeFilePath(s string) string {
	if s == "/" {
		return "root"
	}

	return strings.ReplaceAll(strings.TrimPrefix(s, "/"), "/", "_")
}
