package processor

import (
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/go/types/hashable"
	"urus.city/projects/hardware/engine/schema"
)

func TestShuffleProviderNewProcessor(t *testing.T) {
	ktx := NewContext(nil).
		WithSchema([]schema.ChannelWithSyncGroups{
			{Channel: "a", Groups: []schema.SyncGroup{"g1"}},
			{Channel: "b", Groups: []schema.SyncGroup{"g1"}},
			{Channel: "c", Groups: []schema.SyncGroup{"g2"}},
		})

	testProvideNewProcessorCases(t, []providerNewProcessorCase{
		{
			name:     "no rules",
			provider: NewShuffleProvider(),
			ktx:      ktx,

			expProc:     newShuffleProcessor([]ShuffleRule{}),
			expOutChema: []schema.ChannelWithSyncGroups{},
		},
		{
			name: "rename and pass",
			provider: NewShuffleProvider(
				ShuffleRule{Channel: "a", As: "a_renamed"},
				ShuffleRule{Channel: "c"},
			),
			ktx: ktx,

			expProc: newShuffleProcessor([]ShuffleRule{
				{Channel: "a", As: "a_renamed"},
				{Channel: "c"},
			}),
			expOutChema: []schema.ChannelWithSyncGroups{
				{Channel: "a_renamed", Groups: []schema.SyncGroup{"g1"}},
				{Channel: "c", Groups: []schema.SyncGroup{"g2"}},
			},
		},
		{
			name: "glob: complicated",
			provider: NewShuffleProvider(
				ShuffleRule{Channel: "a", As: "a_renamed"},
				ShuffleRule{Channel: "*"},
				ShuffleRule{Channel: "*", As: "pref/*"},
			),
			ktx: ktx,

			expProc: newShuffleProcessor([]ShuffleRule{
				{Channel: "a", As: "a_renamed"},
				{Channel: "b"},
				{Channel: "c"},
				{Channel: "b", As: "pref/b"},
				{Channel: "c", As: "pref/c"},
			}),
			expOutChema: []schema.ChannelWithSyncGroups{
				{Channel: "a_renamed", Groups: []schema.SyncGroup{"g1"}},
				{Channel: "b", Groups: []schema.SyncGroup{"g1"}},
				{Channel: "c", Groups: []schema.SyncGroup{"g2"}},
				{Channel: "pref/b", Groups: []schema.SyncGroup{"g1"}},
				{Channel: "pref/c", Groups: []schema.SyncGroup{"g2"}},
			},
		},
		{
			name: "glob: rest only",
			provider: NewShuffleProvider(
				ShuffleRule{Channel: "*"},
			),
			ktx: ktx,

			expProc: newShuffleProcessor([]ShuffleRule{
				{Channel: "a"},
				{Channel: "b"},
				{Channel: "c"},
			}),
			expOutChema: []schema.ChannelWithSyncGroups{
				{Channel: "a", Groups: []schema.SyncGroup{"g1"}},
				{Channel: "b", Groups: []schema.SyncGroup{"g1"}},
				{Channel: "c", Groups: []schema.SyncGroup{"g2"}},
			},
		},
		{
			name: "glob: rest @ end",
			provider: NewShuffleProvider(
				ShuffleRule{Channel: "a"},
				ShuffleRule{Channel: "*"},
			),
			ktx: ktx,

			expProc: newShuffleProcessor([]ShuffleRule{
				{Channel: "a"},
				{Channel: "b"},
				{Channel: "c"},
			}),
			expOutChema: []schema.ChannelWithSyncGroups{
				{Channel: "a", Groups: []schema.SyncGroup{"g1"}},
				{Channel: "b", Groups: []schema.SyncGroup{"g1"}},
				{Channel: "c", Groups: []schema.SyncGroup{"g2"}},
			},
		},
		{
			name: "glob: rest @ beginning",
			provider: NewShuffleProvider(
				ShuffleRule{Channel: "*"},
				ShuffleRule{Channel: "a"},
			),
			ktx: ktx,

			expProc: newShuffleProcessor([]ShuffleRule{
				{Channel: "a"},
				{Channel: "b"},
				{Channel: "c"},
			}),
			expOutChema: []schema.ChannelWithSyncGroups{
				{Channel: "a", Groups: []schema.SyncGroup{"g1"}},
				{Channel: "b", Groups: []schema.SyncGroup{"g1"}},
				{Channel: "c", Groups: []schema.SyncGroup{"g2"}},
			},
		},
		{
			name: "glob: rest @ middle",
			provider: NewShuffleProvider(
				ShuffleRule{Channel: "a"},
				ShuffleRule{Channel: "*"},
				ShuffleRule{Channel: "b"},
			),
			ktx: ktx,

			expProc: newShuffleProcessor([]ShuffleRule{
				{Channel: "a"},
				{Channel: "b"},
				{Channel: "c"},
			}),
			expOutChema: []schema.ChannelWithSyncGroups{
				{Channel: "a", Groups: []schema.SyncGroup{"g1"}},
				{Channel: "b", Groups: []schema.SyncGroup{"g1"}},
				{Channel: "c", Groups: []schema.SyncGroup{"g2"}},
			},
		},
		// bad schema cases
		{
			name: "bad schema: one channel missing",
			provider: NewShuffleProvider(
				ShuffleRule{Channel: "a", As: "a_renamed"},
				ShuffleRule{Channel: "nonexist"},
			),
			ktx: ktx,

			expErr: &schema.CheckError{
				InputChannels: []schema.ChannelWithSyncGroups{
					{Channel: "a", Groups: []schema.SyncGroup{"g1"}},
					{Channel: "b", Groups: []schema.SyncGroup{"g1"}},
					{Channel: "c", Groups: []schema.SyncGroup{"g2"}},
				},
				MissingChannels:   []schema.Channel{"nonexist"},
				AmbiguousChannels: nil,
				UnsyncGroups:      nil,
			},
		},
		{
			name: "bad schema: ambiguous channels",
			provider: NewShuffleProvider(
				ShuffleRule{Channel: "a", As: "a_renamed"},
			),
			ktx: ktx.WithSchema([]schema.ChannelWithSyncGroups{
				{Channel: "a", Groups: []schema.SyncGroup{"g1"}},
				{Channel: "a", Groups: []schema.SyncGroup{"g2"}},
				{Channel: "b", Groups: []schema.SyncGroup{"g2"}},
				{Channel: "b", Groups: []schema.SyncGroup{"g2"}},
			}),

			expErr: &schema.CheckError{
				InputChannels: []schema.ChannelWithSyncGroups{
					{Channel: "a", Groups: []schema.SyncGroup{"g1"}},
					{Channel: "a", Groups: []schema.SyncGroup{"g2"}},
					{Channel: "b", Groups: []schema.SyncGroup{"g2"}},
					{Channel: "b", Groups: []schema.SyncGroup{"g2"}},
				},
				MissingChannels:   nil,
				AmbiguousChannels: []schema.Channel{"a", "a"},
				UnsyncGroups:      nil,
			},
		},
	})
}

func TestShuffleProviderHashableParams(t *testing.T) {
	r := require.New(t)

	p := NewShuffleProvider(
		ShuffleRule{Channel: "a", As: "a_renamed"},
		ShuffleRule{Channel: "b", As: "b_renamed"},
	)

	hp := p.HashableParams()
	r.Equal(
		hashable.Tagged("Shuffle", hashable.UnorderedList(
			hashable.Map{
				"channel": hashable.String("a"),
				"as":      hashable.String("a_renamed"),
			},
			hashable.Map{
				"channel": hashable.String("b"),
				"as":      hashable.String("b_renamed"),
			},
		)),
		hp,
	)
}
