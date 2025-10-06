package processor

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

func TestFilterProcessorProcess(t *testing.T) {
	r := require.New(t)

	prov, err := NewFilterProvider(`ch['x/a'] + ch['y'] > 10`)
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

	// predicate is true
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
					"x/a": 1.0,
					"y":   10.0,
				},
			},
		},
		toMutData(res),
	)

	// predicate is false
	res, err = proc.Process(context.Background(), data.Data{
		TimestampMS: 123,
		Values: data.Values{
			"x/a": 1.0,
			"y":   2.0,
		},
	}.ToImmutable())
	r.NoError(err)

	r.Equal(
		[]data.Data{},
		toMutData(res),
	)

	// one of the channels referenced by the predicate is not present
	res, err = proc.Process(context.Background(), data.Data{
		TimestampMS: 123,
		Values: data.Values{
			"y": 10.0,
		},
	}.ToImmutable())
	r.NoError(err)

	r.Equal(
		[]data.Data{},
		toMutData(res),
	)
}

func TestFilterProcessorProcessNoDataRefs(t *testing.T) {
	r := require.New(t)

	prov, err := NewFilterProvider(`time > 0`)
	r.NoError(err)

	proc, _, err := prov.NewProcessor(NewContext(nil).WithSchema([]schema.ChannelWithSyncGroups{
		{
			Channel: "x/a",
			Groups:  []schema.SyncGroup{"g1"},
		},
	}))
	r.NoError(err)

	// predicate is true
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
					"x/a": 1.0,
				},
			},
		},
		toMutData(res),
	)
}
