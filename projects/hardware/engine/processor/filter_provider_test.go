package processor

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/go/types/hashable"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

func TestFilterProviderNewProcessor(t *testing.T) {
	r := require.New(t)

	prov, err := NewFilterProvider(`ch['a'] + ch['b'] > 2`)
	r.NoError(err)

	proc, outSchema, err := prov.NewProcessor(
		NewContext(nil).WithSchema([]schema.ChannelWithSyncGroups{
			{Channel: "a", Groups: []schema.SyncGroup{"g1", "g2", "g4"}},
			{Channel: "b", Groups: []schema.SyncGroup{"g2", "g5"}},
			{Channel: "c", Groups: []schema.SyncGroup{"g7"}},
		}),
	)
	r.NoError(err)
	r.Equal(
		[]schema.ChannelWithSyncGroups{
			{Channel: "a", Groups: []schema.SyncGroup{"g1", "g2", "g4"}},
			{Channel: "b", Groups: []schema.SyncGroup{"g2", "g5"}},
			{Channel: "c", Groups: []schema.SyncGroup{"g7"}},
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
					"a": 1,
					"b": 2,
					"c": 4,
					"d": 5,
				},
			},
		},
		toMutData(res),
	)
}

func TestFilterProviderNewProcessorNoChannelRefs(t *testing.T) {
	r := require.New(t)

	prov, err := NewFilterProvider(`time > 2`)
	r.NoError(err)

	proc, outSchema, err := prov.NewProcessor(
		NewContext(nil).WithSchema([]schema.ChannelWithSyncGroups{
			{Channel: "a", Groups: []schema.SyncGroup{"g1", "g2", "g4"}},
			{Channel: "b", Groups: []schema.SyncGroup{"g2", "g5"}},
			{Channel: "c", Groups: []schema.SyncGroup{"g7"}},
		}),
	)
	r.NoError(err)
	r.Equal(
		[]schema.ChannelWithSyncGroups{
			{Channel: "a", Groups: []schema.SyncGroup{"g1", "g2", "g4"}},
			{Channel: "b", Groups: []schema.SyncGroup{"g2", "g5"}},
			{Channel: "c", Groups: []schema.SyncGroup{"g7"}},
		},
		outSchema,
	)

	res, err := proc.Process(context.Background(), data.Data{
		TimestampMS: 13,
		Values: data.Values{
			"d": 5,
		},
	}.ToImmutable())
	r.NoError(err)
	r.Equal(
		[]data.Data{
			{
				TimestampMS: 13,
				Values: data.Values{
					"d": 5,
				},
			},
		},
		toMutData(res),
	)
}

func TestFilterProviderNewProcessorBadSchema(t *testing.T) {
	r := require.New(t)

	prov, err := NewFilterProvider(`ch['a'] + ch['b'] > 0`)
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
			}),

			expErr: &schema.CheckError{
				InputChannels: []schema.ChannelWithSyncGroups{
					{Channel: "a", Groups: []schema.SyncGroup{"grp1"}},
					{Channel: "c", Groups: []schema.SyncGroup{"grp2"}},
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
			}),

			expErr: &schema.CheckError{
				InputChannels: []schema.ChannelWithSyncGroups{
					{Channel: "a", Groups: []schema.SyncGroup{"grp1"}},
					{Channel: "b", Groups: []schema.SyncGroup{"grp2"}},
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

func TestFilterProviderNewProcessorExprCompilationErr(t *testing.T) {
	r := require.New(t)

	// syntax error
	prov, err := NewFilterProvider(`x + ch'o?`)
	r.NoError(err)

	_, _, err = prov.NewProcessor(NewContext(nil))
	r.Error(err)
	r.ErrorContains(err, "compile predicate expr: compile: literal not terminated (1:10)")

	// wrong expr type (float64 instead of bool)
	prov, err = NewFilterProvider(`1 + 2.0`)
	r.NoError(err)

	_, _, err = prov.NewProcessor(NewContext(nil))
	r.Error(err)
	r.ErrorContains(err, "compile predicate expr: compile: expected bool, but got float64")
}

func TestFilterProviderHashableParams(t *testing.T) {
	r := require.New(t)

	prov, err := NewFilterProvider(`1 == time + ch['x/a'] + ch['y'] + sin(1)  `)
	r.NoError(err)

	r.Equal(
		hashable.Tagged("FilterProc", hashable.Map{
			"pred_expr": hashable.String("1 == time + ch['x/a'] + ch['y'] + sin(1)"),
		}),
		prov.HashableParams(),
	)
}
