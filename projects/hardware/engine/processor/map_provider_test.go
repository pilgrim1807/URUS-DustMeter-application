package processor

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/go/types/hashable"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

func TestMapProviderNewProcessor(t *testing.T) {
	r := require.New(t)

	prov, err := NewMapProvider([]ExprBinding{
		{
			OutputChannel: "computed1",
			ExprString:    `ch['a'] + ch['b']`,
		},
		{
			OutputChannel: "computed2",
			ExprString:    `ch['c'] + ch['d']`,
		},
	})
	r.NoError(err)

	proc, outSchema, err := prov.NewProcessor(
		NewContext(nil).WithSchema([]schema.ChannelWithSyncGroups{
			{Channel: "a", Groups: []schema.SyncGroup{"g1", "g2", "g4"}},
			{Channel: "b", Groups: []schema.SyncGroup{"g1", "g2", "g5"}},
			{Channel: "c", Groups: []schema.SyncGroup{"g2", "g5"}},
			{Channel: "d", Groups: []schema.SyncGroup{"g5"}},
		}),
	)
	r.NoError(err)
	r.Equal(
		[]schema.ChannelWithSyncGroups{
			{Channel: "computed1", Groups: []schema.SyncGroup{"g1", "g2"}},
			{Channel: "computed2", Groups: []schema.SyncGroup{"g5"}},
		},
		outSchema,
	)

	res, err := proc.Process(context.Background(), data.Data{
		TimestampMS: 13,
		Values: data.Values{
			"a": 1,
			"b": 2,
			"c": 4,
			"d": 5,
		},
	}.ToImmutable())
	r.NoError(err)
	r.Equal(
		[]data.Data{
			{
				TimestampMS: 13,
				Values: data.Values{
					"computed1": 3,
					"computed2": 9,
				},
			},
		},
		toMutData(res),
	)
}

func TestMapProviderNewProcessorNoChannelRefs(t *testing.T) {
	r := require.New(t)

	prov, err := NewMapProvider([]ExprBinding{
		{
			OutputChannel: "computed1",
			ExprString:    `time`,
		},
		{
			OutputChannel: "computed2",
			ExprString:    `147`,
		},
	})
	r.NoError(err)

	proc, outSchema, err := prov.NewProcessor(
		NewContext(nil).WithSchema([]schema.ChannelWithSyncGroups{
			{Channel: "a", Groups: []schema.SyncGroup{"g1", "g2", "g4"}},
			{Channel: "b", Groups: []schema.SyncGroup{"g1", "g2", "g5"}},
			{Channel: "c", Groups: []schema.SyncGroup{"g2", "g5"}},
			{Channel: "d", Groups: []schema.SyncGroup{"g5"}},
		}),
	)
	r.NoError(err)
	r.Equal(
		[]schema.ChannelWithSyncGroups{
			{Channel: "computed1", Groups: []schema.SyncGroup{"g1", "g2", "g4", "g5"}},
			{Channel: "computed2", Groups: []schema.SyncGroup{"g1", "g2", "g4", "g5"}},
		},
		outSchema,
	)

	res, err := proc.Process(context.Background(), data.Data{
		TimestampMS: 13,
		Values: data.Values{
			"a": 1,
		},
	}.ToImmutable())
	r.NoError(err)
	r.Equal(
		[]data.Data{
			{
				TimestampMS: 13,
				Values: data.Values{
					"computed1": 13,
					"computed2": 147,
				},
			},
		},
		toMutData(res),
	)

	res, err = proc.Process(context.Background(), data.Data{
		TimestampMS: 13,
		Values: data.Values{
			"b": 1,
		},
	}.ToImmutable())
	r.NoError(err)
	r.Equal(
		[]data.Data{
			{
				TimestampMS: 13,
				Values: data.Values{
					"computed1": 13,
					"computed2": 147,
				},
			},
		},
		toMutData(res),
	)
}

func TestMapProviderNewProcessorBadSchema(t *testing.T) {
	r := require.New(t)

	prov, err := NewMapProvider([]ExprBinding{
		{
			OutputChannel: "computed1",
			ExprString:    `ch['a'] + ch['b']`,
		},
	})
	r.NoError(err)

	ktx := NewContext(nil)

	testProvideNewProcessorCases(t, []providerNewProcessorCase{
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

func TestMapProviderNewProcessorExprCompilationErr(t *testing.T) {
	r := require.New(t)

	// syntax error
	prov, err := NewMapProvider([]ExprBinding{
		{
			OutputChannel: "computed1",
			ExprString:    `x + ch'o?`,
		},
	})
	r.NoError(err)

	_, _, err = prov.NewProcessor(NewContext(nil))
	r.Error(err)
	r.ErrorContains(err, "compile expr for output channel 'computed1': compile: literal not terminated (1:10)")

	// wrong expr type (bool instead of float64)
	prov, err = NewMapProvider([]ExprBinding{
		{
			OutputChannel: "computed1",
			ExprString:    `1 == 2`,
		},
	})
	r.NoError(err)

	_, _, err = prov.NewProcessor(NewContext(nil))
	r.Error(err)
	r.ErrorContains(err, "compile expr for output channel 'computed1': compile: expected float64, but got bool")
}

func TestMapProviderHashableParams(t *testing.T) {
	r := require.New(t)

	prov, err := NewMapProvider([]ExprBinding{
		{
			OutputChannel: "some_out_ch",
			ExprString:    `time + ch['x/a'] + ch['y'] + sin(1)  `,
		},
	})
	r.NoError(err)

	r.Equal(
		hashable.Tagged("MapProc", hashable.Map{
			"exprs": hashable.UnorderedList(
				hashable.Map{
					"out":  hashable.String("some_out_ch"),
					"expr": hashable.String("time + ch['x/a'] + ch['y'] + sin(1)"),
				},
			),
		}),
		prov.HashableParams(),
	)
}
