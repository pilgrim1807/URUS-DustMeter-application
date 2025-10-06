package aggregate

import (
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/go/types/hashable"
	"urus.city/projects/hardware/engine/schema"
)

func TestMeanAggregateProviderCheckSchema(t *testing.T) {
	r := require.New(t)

	ap, err := NewMeanAggregateProvider(MeanParams{
		Channels: []MeanChannelConfig{
			{In: "a", Out: "a_avg"},
			{In: "b", Out: "b_avg"},
		},
		MinSamples: 3,
	})
	r.NoError(err)

	// check schema without error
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
				Channel: "a_avg",
				Groups:  nil,
			},
			{
				Channel: "b_avg",
				Groups:  nil,
			},
		},
		outSchema,
	)

	// check schema with error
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

func TestMeanAggregateProviderNewAggregate(t *testing.T) {
	r := require.New(t)

	ap, err := NewMeanAggregateProvider(MeanParams{
		Channels: []MeanChannelConfig{
			{In: "a", Out: "a_avg"},
			{In: "b", Out: "b_avg"},
		},
		MinSamples: 3,
	})
	r.NoError(err)

	r.Equal(
		newMeanAggregate(
			[]MeanChannelConfig{
				{In: "a", Out: "a_avg"},
				{In: "b", Out: "b_avg"},
			},
			3,
		),
		ap.NewAggregate(),
	)
}

func TestMeanAggregateProviderHashableParams(t *testing.T) {
	r := require.New(t)

	ap, err := NewMeanAggregateProvider(MeanParams{
		Channels: []MeanChannelConfig{
			{In: "a", Out: "a_avg"},
			{In: "b", Out: "b_avg"},
		},
		MinSamples: 3,
	})
	r.NoError(err)

	r.Equal(
		hashable.Tagged("Mean", hashable.Map{
			"min_samples": hashable.Number(uint(3)),
			"channels": hashable.UnorderedList(
				hashable.Map{
					"in":  hashable.String("a"),
					"out": hashable.String("a_avg"),
				},
				hashable.Map{
					"in":  hashable.String("b"),
					"out": hashable.String("b_avg"),
				},
			),
		}),
		ap.HashableParams(),
	)
}
