package processor

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/go/types/hashable"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

func TestCombineProcessorProcess(t *testing.T) {
	r := require.New(t)

	p := newCombineProcessor(&CombineBasicOp{
		OpName: "smth1",
		OpInputChannels: []schema.Channel{
			"a",
			"b",
		},
		OpOutputChannels: []schema.Channel{
			"computed1",
			"computed2",
		},
		OpHashableParams: hashable.Unit(),
		CombineFn: func(vals *data.ImmutableValues) (*data.ImmutableValues, error) {
			vsmut := vals.ToMutable()
			return data.Values{
				"computed1": vsmut["b"],
				"computed2": vsmut["a"],
			}.ToImmutable(), nil
		},
	})

	ctx := context.Background()

	res, err := p.Process(ctx, data.Data{
		TimestampMS: 111,
		Values: data.Values{
			"a": 1,
			"b": 2,
			"c": 3,
		},
	}.ToImmutable())
	r.NoError(err)
	r.Equal(
		[]data.Data{
			{
				TimestampMS: 111,
				Values: data.Values{
					"computed1": 2,
					"computed2": 1,
				},
			},
		},
		toMutData(res),
	)
}
