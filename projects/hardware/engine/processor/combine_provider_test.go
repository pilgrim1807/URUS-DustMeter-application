package processor

import (
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/go/types/hashable"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

func TestCombineProviderNewProcessor(t *testing.T) {
	r := require.New(t)

	op := &CombineBasicOp{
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
		CombineFn: func(*data.ImmutableValues) (*data.ImmutableValues, error) {
			panic("unreachable")
		},
	}
	prov, err := NewCombineProvider(op)
	r.NoError(err)

	ktx := NewContext(nil)

	testProvideNewProcessorCases(t, []providerNewProcessorCase{
		{
			name:     "ok",
			provider: prov,
			ktx: ktx.WithSchema([]schema.ChannelWithSyncGroups{
				{Channel: "a", Groups: []schema.SyncGroup{"grp1"}},
				{Channel: "b", Groups: []schema.SyncGroup{"grp1"}},
				{Channel: "c", Groups: []schema.SyncGroup{"grp2"}},
				{Channel: "xxx", Groups: []schema.SyncGroup{"grp2xxx"}},
			}),

			expProc: newCombineProcessor(op),
			expOutChema: []schema.ChannelWithSyncGroups{
				{
					Channel: "computed1",
					Groups:  []schema.SyncGroup{"grp1"},
				},
				{
					Channel: "computed2",
					Groups:  []schema.SyncGroup{"grp1"},
				},
			},
		},
		{
			name:     "ok: multiple common groups",
			provider: prov,
			ktx: ktx.WithSchema([]schema.ChannelWithSyncGroups{
				{Channel: "a", Groups: []schema.SyncGroup{"grp1", "grp2", "grpX"}},
				{Channel: "b", Groups: []schema.SyncGroup{"grp1", "grp2"}},
				{Channel: "c", Groups: []schema.SyncGroup{"grp2"}},
				{Channel: "xxx", Groups: []schema.SyncGroup{"grp2xxx"}},
			}),

			expProc: newCombineProcessor(op),
			expOutChema: []schema.ChannelWithSyncGroups{
				{
					Channel: "computed1",
					Groups:  []schema.SyncGroup{"grp1", "grp2"},
				},
				{
					Channel: "computed2",
					Groups:  []schema.SyncGroup{"grp1", "grp2"},
				},
			},
		},
		// bad schema cases
		{
			name:     "bad schema: one channel missing",
			provider: prov,
			ktx: ktx.WithSchema([]schema.ChannelWithSyncGroups{
				{Channel: "a", Groups: []schema.SyncGroup{"grp1"}},
				{Channel: "c", Groups: []schema.SyncGroup{"grp2"}},
				{Channel: "xxx", Groups: []schema.SyncGroup{"grp2xxx"}},
			}),

			expErr: &schema.CheckError{
				InputChannels: []schema.ChannelWithSyncGroups{
					{Channel: "a", Groups: []schema.SyncGroup{"grp1"}},
					{Channel: "c", Groups: []schema.SyncGroup{"grp2"}},
					{Channel: "xxx", Groups: []schema.SyncGroup{"grp2xxx"}},
				},
				MissingChannels:   []schema.Channel{"b"},
				AmbiguousChannels: nil,
				UnsyncGroups:      nil,
			},
		},
		{
			name:     "bad schema: channels are not in-sync",
			provider: prov,
			ktx: ktx.WithSchema([]schema.ChannelWithSyncGroups{
				{Channel: "a", Groups: []schema.SyncGroup{"grp1"}},
				{Channel: "b", Groups: []schema.SyncGroup{"grp2"}},
				{Channel: "c", Groups: []schema.SyncGroup{"grp2"}},
				{Channel: "xxx", Groups: []schema.SyncGroup{"grp2xxx"}},
			}),

			expErr: &schema.CheckError{
				InputChannels: []schema.ChannelWithSyncGroups{
					{Channel: "a", Groups: []schema.SyncGroup{"grp1"}},
					{Channel: "b", Groups: []schema.SyncGroup{"grp2"}},
					{Channel: "c", Groups: []schema.SyncGroup{"grp2"}},
					{Channel: "xxx", Groups: []schema.SyncGroup{"grp2xxx"}},
				},
				MissingChannels:   nil,
				AmbiguousChannels: nil,
				UnsyncGroups: [][]schema.ChannelWithSyncGroups{
					{
						{Channel: "a", Groups: []schema.SyncGroup{"grp1"}},
						{Channel: "b", Groups: []schema.SyncGroup{"grp2"}},
					},
				},
			},
		},
	})
}

func TestCombineProviderHashableParams(t *testing.T) {
	r := require.New(t)

	prov, err := NewCombineProvider(&CombineBasicOp{
		OpName: "smth1",
		OpInputChannels: []schema.Channel{
			"a",
			"b",
		},
		OpOutputChannels: []schema.Channel{
			"computed1",
			"computed2",
		},
		OpHashableParams: hashable.String("op_params"),
		CombineFn: func(*data.ImmutableValues) (*data.ImmutableValues, error) {
			panic("unreachable")
		},
	})
	r.NoError(err)

	r.Equal(
		hashable.Tagged("Combine", hashable.Map{
			"name": hashable.String("smth1"),
			"input_channels": hashable.OrderedList(
				hashable.String("a"),
				hashable.String("b"),
			),
			"output_channels": hashable.OrderedList(
				hashable.String("computed1"),
				hashable.String("computed2"),
			),
			"params": hashable.String("op_params"),
		}),
		prov.HashableParams(),
	)
}
