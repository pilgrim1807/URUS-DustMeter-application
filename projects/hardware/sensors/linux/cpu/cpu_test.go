package cpu

import (
	"context"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/shirou/gopsutil/v3/load"
	"github.com/stretchr/testify/require"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

func TestAll(t *testing.T) {
	ctx := context.Background()
	r := require.New(t)
	ctrl := gomock.NewController(t)

	statsProviderM := NewMockStatsProvider(ctrl)

	statsProviderM.EXPECT().
		CPUCount(true).
		Return(2, nil).
		Times(1)

	statsProviderM.EXPECT().
		CPUPercentWithContext(ctx, 100*time.Millisecond, true).
		Return([]float64{10, 20}, nil).
		Times(1)

	statsProviderM.EXPECT().
		LoadAvgWithContext(ctx).
		Return(&load.AvgStat{
			Load1:  1,
			Load5:  2,
			Load15: 3,
		}, nil).
		Times(1)

	statsProviderM.EXPECT().
		UptimeWithContext(ctx).
		Return(uint64(123), nil).
		Times(1)

	drv, err := New(statsProviderM)
	r.NoError(err)

	out, err := drv.Poll(ctx)
	r.NoError(err)
	r.Equal(data.Values{
		"cores":               2,
		"load_avg_1":          1,
		"load_avg_5":          2,
		"load_avg_15":         3,
		"uptime":              123,
		"core0_percent_usage": 10,
		"core1_percent_usage": 20,
	}, out)

	r.Equal([]schema.Channel{
		ChannelCores,
		ChannelLoadAvg1,
		ChannelLoadAvg5,
		ChannelLoadAvg15,
		ChannelUptime,
		"core0_percent_usage",
		"core1_percent_usage",
	}, drv.OutputChannels())
}
