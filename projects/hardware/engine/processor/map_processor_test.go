package processor

import (
	"context"
	"math"
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

func TestMapProcessorProcess(t *testing.T) {
	r := require.New(t)

	prov, err := NewMapProvider([]ExprBinding{
		{
			OutputChannel: "some_out_ch1",
			ExprString:    `time + ch['x/a'] + ch['y'] + sin(1)`,
		},
		{
			OutputChannel: "some_out_ch2",
			ExprString:    `ch['y']`,
		},
	})
	r.NoError(err)

	proc, _, err := prov.NewProcessor(NewContext(nil).WithSchema([]schema.ChannelWithSyncGroups{
		{
			Channel: "x/a",
			Groups:  []schema.SyncGroup{"g1"},
		},
		{
			Channel: "y",
			Groups:  []schema.SyncGroup{"g1"},
		},
	}))

	r.NoError(err)

	res, err := proc.Process(context.Background(), data.Data{
		TimestampMS: 123,
		Values: data.Values{
			"x/a": 1.0,
			"y":   10.0,
		},
	}.ToImmutable())
	r.NoError(err)

	r.Equal(
		[]data.Data{
			{
				TimestampMS: 123,
				Values: data.Values{
					"some_out_ch1": 123 + 1.0 + 10.0 + math.Sin(1),
					"some_out_ch2": 10.0,
				},
			},
		},
		toMutData(res),
	)

	// one of the channels is not present
	res, err = proc.Process(context.Background(), data.Data{
		TimestampMS: 123,
		Values: data.Values{
			"y": 10.0,
		},
	}.ToImmutable())
	r.NoError(err)

	r.Equal(
		[]data.Data{
			{
				TimestampMS: 123,
				Values: data.Values{
					"some_out_ch2": 10.0,
				},
			},
		},
		toMutData(res),
	)
}

func TestMapProcessorProcessNoDataRefs(t *testing.T) {
	r := require.New(t)

	prov, err := NewMapProvider([]ExprBinding{
		{
			OutputChannel: "some_out_ch1",
			ExprString:    `147`,
		},
	})
	r.NoError(err)

	proc, _, err := prov.NewProcessor(NewContext(nil).WithSchema([]schema.ChannelWithSyncGroups{
		{
			Channel: "x/a",
			Groups:  []schema.SyncGroup{"g1"},
		},
	}))

	r.NoError(err)

	res, err := proc.Process(context.Background(), data.Data{
		TimestampMS: 123,
		Values: data.Values{
			"x/a": 1.0,
		},
	}.ToImmutable())
	r.NoError(err)

	r.Equal(
		[]data.Data{
			{
				TimestampMS: 123,
				Values: data.Values{
					"some_out_ch1": 147,
				},
			},
		},
		toMutData(res),
	)
}
