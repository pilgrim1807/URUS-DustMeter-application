package cpu

import (
	"context"
	"fmt"
	"time"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/engine/source"
)

var _ source.PollableSource = (*cpuStat)(nil)

type cpuStat struct {
	cores         int
	statsProvider StatsProvider
}

// New ...
func New(statsProvider StatsProvider) (source.PollableSource, error) {
	cores, err := statsProvider.CPUCount(true)
	if err != nil {
		return nil, errors.Wrap(err, "get cpu count")
	}

	return &cpuStat{
		cores:         cores,
		statsProvider: statsProvider,
	}, nil
}

// Poll ...
func (stats *cpuStat) Poll(ctx context.Context) (data.Values, error) {
	usage, err := stats.statsProvider.CPUPercentWithContext(ctx, 100*time.Millisecond, true)
	if err != nil {
		return nil, errors.Wrap(err, "get load average")
	}

	la, err := stats.statsProvider.LoadAvgWithContext(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "get load average")
	}

	uptime, err := stats.statsProvider.UptimeWithContext(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "get uptime")
	}

	readings := data.Values{
		ChannelCores:     float64(stats.cores),
		ChannelLoadAvg1:  la.Load1,
		ChannelLoadAvg5:  la.Load5,
		ChannelLoadAvg15: la.Load15,
		ChannelUptime:    float64(uptime),
	}

	for k, v := range usage {
		channel := fmt.Sprintf("core%d_percent_usage", k)
		readings[channel] = float64(v)
	}

	return readings, nil
}

// OutputChannels ...
func (stats *cpuStat) OutputChannels() []schema.Channel {
	channels := []schema.Channel{
		ChannelCores,
		ChannelLoadAvg1,
		ChannelLoadAvg5,
		ChannelLoadAvg15,
		ChannelUptime,
	}

	for i := 0; i < stats.cores; i++ {
		channels = append(channels, fmt.Sprintf("core%d_percent_usage", i))
	}

	return channels
}
