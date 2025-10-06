package processor

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/engine/data"
)

func TestShuffleProcessorProcess(t *testing.T) {
	r := require.New(t)

	p := newShuffleProcessor(
		[]ShuffleRule{
			{Channel: "a"},
			{Channel: "b", As: "b_renamed"},
		},
	)

	ctx := context.Background()

	res, err := p.Process(ctx, data.Data{
		TimestampMS: 1,
		Values: data.Values{
			"a": 10,
			"b": 20,
			"c": 30,
		},
	}.ToImmutable())
	r.NoError(err)
	r.Equal(
		[]data.Data{
			{
				TimestampMS: 1,
				Values: data.Values{
					"a":         10,
					"b_renamed": 20,
				},
			},
		},
		toMutData(res),
	)
}
