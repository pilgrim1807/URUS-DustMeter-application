package aggregate

import (
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/go/types/hashable"
	"urus.city/projects/hardware/engine/schema"
)

func TestMinMaxProviderCheckSchema(t *testing.T) {
	r := require.New(t)

	ap, err := NewMinMaxAggregateProvider(MinMaxParams{
		Channels: []MinMaxChannelConfig{
			{In: "a", OutMin: "a_min", OutMax: "a_max"},
			{In: "b", OutMin: "b_min", OutMax: "b_max"},
		},
	})

	r.NoError(err)

	// a-ok
	outSchema, err := ap.CheckSchema(
		[]schema.ChannelWithSyncGroups{
			{
				Channel: "a",
				Groups:  []schema.SyncGroup{"g1"},
			},
			{
				Channel: "b",
				Groups:  []schema.SyncGroup{"g2"},
			},
		},
	)
	r.NoError(err)

	r.Equal(
		[]schema.ChannelWithSyncGroups{
			{
				Channel: "a_min",
			},
			{
				Channel: "a_max",
			},
			{
				Channel: "b_min",
			},
			{
				Channel: "b_max",
			},
		},
		outSchema,
	)

	// no input channels
	_, err = ap.CheckSchema(
		[]schema.ChannelWithSyncGroups{
			{
				Channel: "c",
				Groups:  []schema.SyncGroup{"g1"},
			},
		},
	)
	r.Error(err)
	r.Equal(
		&schema.CheckError{
			InputChannels: []schema.ChannelWithSyncGroups{
				{
					Channel: "c",
					Groups:  []schema.SyncGroup{"g1"},
				},
			},
			MissingChannels:   []schema.Channel{"a", "b"},
			AmbiguousChannels: nil,
			UnsyncGroups:      nil,
		},
		err,
	)
}

func TestMinMaxProviderNewAggregate(t *testing.T) {
	r := require.New(t)

	ap, err := NewMinMaxAggregateProvider(MinMaxParams{
		Channels: []MinMaxChannelConfig{
			{In: "a", OutMin: "a_min", OutMax: "a_max"},
			{In: "b", OutMin: "b_min", OutMax: "b_max"},
		},
	})
	r.NoError(err)

	r.Equal(
		newMinMaxAggregate(
			[]MinMaxChannelConfig{
				{In: "a", OutMin: "a_min", OutMax: "a_max"},
				{In: "b", OutMin: "b_min", OutMax: "b_max"},
			},
		),
		ap.NewAggregate(),
	)
}

func TestMinMaxProviderHashableParams(t *testing.T) {
	r := require.New(t)

	ap, err := NewMinMaxAggregateProvider(MinMaxParams{
		Channels: []MinMaxChannelConfig{
			{In: "a", OutMin: "a_min", OutMax: "a_max"},
			{In: "b", OutMin: "b_min", OutMax: "b_max"},
		},
	})
	r.NoError(err)

	r.Equal(
		hashable.Tagged("MinMax", hashable.Map{
			"channels": hashable.UnorderedList(
				hashable.Map{
					"in":  hashable.String("a"),
					"min": hashable.String("a_min"),
					"max": hashable.String("a_max"),
				},
				hashable.Map{
					"in":  hashable.String("b"),
					"min": hashable.String("b_min"),
					"max": hashable.String("b_max"),
				},
			),
		}),
		ap.HashableParams(),
	)
}
