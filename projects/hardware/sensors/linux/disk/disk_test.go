package disk

import (
	"context"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/stretchr/testify/require"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

func TestSanitizeFilePath(t *testing.T) {
	type testCase struct {
		in     string
		expOut string
	}

	tcs := []testCase{
		{
			in:     "/",
			expOut: "root",
		},
		{
			in:     "/var/log",
			expOut: "var_log",
		},
	}

	for _, tc := range tcs {
		t.Run(tc.in, func(t *testing.T) {
			r := require.New(t)

			sanitized := sanitizeFilePath(tc.in)
			r.Equal(tc.expOut, sanitized)
		})
	}
}

func TestPoll(t *testing.T) {
	r := require.New(t)
	ctx := context.Background()
	mockCtrl := gomock.NewController(t)

	providerM := NewMockdiskUsageProvider(mockCtrl)

	providerM.
		EXPECT().
		Partitions(false).
		Return([]disk.PartitionStat{
			{
				Device:     "/dev/mmcblk0p2",
				Mountpoint: "/",
				Fstype:     "ext4",
			},
			{
				Device:     "/dev/mmcblk0p6",
				Mountpoint: "/mnt/data",
				Fstype:     "ext4",
			},
		}, nil).
		Times(1)

	providerM.
		EXPECT().
		UsageWithContext(ctx, "/").
		Return(&disk.UsageStat{
			InodesTotal: 131072,
			InodesUsed:  29502,
			Total:       2040373248,
			Used:        807280640,
			UsedPercent: 42.12873107210342,
		}, nil).
		Times(1)

	providerM.
		EXPECT().
		UsageWithContext(ctx, "/mnt/data").
		Return(&disk.UsageStat{
			InodesTotal: 3670016,
			InodesUsed:  3461,
			Total:       58832551936,
			Used:        2467831808,
			UsedPercent: 4.4217803900984665,
		}, nil).
		Times(1)

	drv, err := newWithProvider(providerM)
	r.NoError(err)

	out, err := drv.Poll(ctx)
	r.NoError(err)
	r.Equal(data.Values{
		"inodes_total_root":           131072,
		"inodes_used_root":            29502,
		"space_total_root":            2040373248,
		"space_used_root":             807280640,
		"space_used_percent_root":     42.12873107210342,
		"inodes_total_mnt_data":       3670016,
		"inodes_used_mnt_data":        3461,
		"space_total_mnt_data":        58832551936,
		"space_used_mnt_data":         2467831808,
		"space_used_percent_mnt_data": 4.4217803900984665,
	}, out)

	r.Equal([]schema.Channel{
		"inodes_total_root",
		"inodes_used_root",
		"space_total_root",
		"space_used_root",
		"space_used_percent_root",
		"inodes_total_mnt_data",
		"inodes_used_mnt_data",
		"space_total_mnt_data",
		"space_used_mnt_data",
		"space_used_percent_mnt_data",
	}, drv.OutputChannels())
}
