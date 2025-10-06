package adc

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

func TestPoll(t *testing.T) {
	r := require.New(t)
	ctx := context.Background()

	input, err := newWithSysfsRoot("testdata", "a1-volt", 0)
	r.NoError(err)

	drv, err := newWithInput(input)
	r.NoError(err)

	out, err := drv.Poll(ctx)
	r.NoError(err)
	r.Equal(data.Values{
		ChannelValue: 5098.9312062589995,
	}, out)

	r.Equal([]schema.Channel{
		ChannelValue,
	}, drv.OutputChannels())
}
