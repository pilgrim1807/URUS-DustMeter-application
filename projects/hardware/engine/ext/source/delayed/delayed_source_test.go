package delayed

import (
	"context"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

func TestDelayedSource(t *testing.T) {
	r := require.New(t)
	mockCtrl := gomock.NewController(t)
	ctx := context.Background()

	var calledAtMS int64

	srcM := NewMockPollableSource(mockCtrl)
	srcM.EXPECT().
		Poll(ctx).
		Do(func(any) {
			calledAtMS = time.Now().UnixMilli()
		}).
		Return(
			data.Values{
				"data": 123,
			},
			nil,
		)

	src, err := New(srcM, 100*time.Millisecond)
	r.NoError(err)

	// delay
	startMS := time.Now().UnixMilli()
	res, err := src.Poll(ctx)
	r.NoError(err)
	r.Equal(data.Values{
		"data": 123,
	}, res)
	expDelayMS := startMS + (100 * time.Millisecond).Milliseconds()
	r.InDelta(
		expDelayMS,
		calledAtMS,
		float64(10),
	)

	// context cancel
	ctx, cancel := context.WithTimeout(ctx, 10*time.Millisecond)
	defer cancel()

	_, err = src.Poll(ctx)
	r.ErrorIs(err, context.DeadlineExceeded)

	// output channels
	srcM.EXPECT().
		OutputChannels().
		Return([]schema.Channel{
			"test_ch1",
			"test_ch2",
		})
	channels := src.OutputChannels()
	r.Equal([]schema.Channel{
		"test_ch1",
		"test_ch2",
	}, channels)
}
