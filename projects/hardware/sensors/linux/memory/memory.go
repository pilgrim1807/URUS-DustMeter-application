package memory

import (
	"context"

	"github.com/shirou/gopsutil/v3/mem"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/engine/source"
)

var _ source.PollableSource = (*memoryStat)(nil)

type memoryStat struct{}

// New ...
func New() source.PollableSource {
	return &memoryStat{}
}

func (*memoryStat) Poll(ctx context.Context) (data.Values, error) {
	v, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return nil, err
	}

	return data.Values{
		ChannelActive:     float64(v.Active),
		ChannelAvailable:  float64(v.Available),
		ChannelBuffers:    float64(v.Buffers),
		ChannelCached:     float64(v.Cached),
		ChannelFree:       float64(v.Free),
		ChannelInactive:   float64(v.Inactive),
		ChannelSwapCached: float64(v.SwapCached),
		ChannelSwapFree:   float64(v.SwapFree),
		ChannelSwapTotal:  float64(v.SwapTotal),
		ChannelTotal:      float64(v.Total),
		ChannelUsed:       float64(v.Used),
	}, nil
}

func (*memoryStat) OutputChannels() []schema.Channel {
	return []schema.Channel{
		ChannelActive,
		ChannelAvailable,
		ChannelBuffers,
		ChannelCached,
		ChannelFree,
		ChannelInactive,
		ChannelSwapCached,
		ChannelSwapFree,
		ChannelSwapTotal,
		ChannelTotal,
		ChannelUsed,
	}
}
