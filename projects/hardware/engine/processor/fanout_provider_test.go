package processor

import (
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/go/types/hashable"
	"urus.city/projects/hardware/engine/schema"
)

func TestFanoutProviderNewProcessor(t *testing.T) {
	pprov1M := newProcProviderMock()
	pprov2M := newProcProviderMock()
	defer pprov1M.AssertExpectations(t)
	defer pprov2M.AssertExpectations(t)

	prov := NewFanoutProvider(pprov1M, pprov2M)

	ktx := NewContext(nil).
		WithSchema([]schema.ChannelWithSyncGroups{
			{Channel: "a", Groups: []schema.SyncGroup{"g1"}},
		})

	pprov1M.
		On(
			"NewProcessor",
			ktx.AddTopologyPathStep("0:mock"),
		).
		Return(
			&testProcessor{"p1"},
			[]schema.ChannelWithSyncGroups{
				{Channel: "b", Groups: []schema.SyncGroup{"g2"}},
			},
			nil,
		)

	pprov2M.
		On(
			"NewProcessor",
			ktx.AddTopologyPathStep("1:mock"),
		).
		Return(
			&testProcessor{"p2"},
			[]schema.ChannelWithSyncGroups{
				{Channel: "c", Groups: []schema.SyncGroup{"g3"}},
			},
			nil,
		)

	testProvideNewProcessorCases(t, []providerNewProcessorCase{
		{
			name:     "ok",
			provider: prov,
			ktx: ktx.WithSchema([]schema.ChannelWithSyncGroups{
				{Channel: "a", Groups: []schema.SyncGroup{"g1"}},
			}),

			expProc: newFanoutProcessor(ktx, []Processor{
				&testProcessor{"p1"},
				&testProcessor{"p2"},
			}),
			expOutChema: []schema.ChannelWithSyncGroups{
				{Channel: "b", Groups: []schema.SyncGroup{"g2"}},
				{Channel: "c", Groups: []schema.SyncGroup{"g3"}},
			},
		},
	})
}

func TestFanoutProviderNewProcessorNested(t *testing.T) {
	r := require.New(t)

	pprov11 := &testProvider{name: "p1"}

	pprov21 := &testProvider{name: "p1"}
	pprov22 := &testProvider{name: "p2"}

	baseKtx := NewContext(nil)

	_, _, err := NewFanoutProvider(
		NewFanoutProvider(
			pprov11,
		),
	).NewProcessor(baseKtx)
	r.NoError(err)

	_, _, err = NewFanoutProvider(
		NewFanoutProvider(
			pprov21,
			pprov22,
		),
	).NewProcessor(baseKtx)
	r.NoError(err)

	r.Equal(pprov21.hash, pprov22.hash, "\nexp: %v\ngot: %v", pprov21.hash, pprov22.hash)
	r.Equal(pprov11.hash, pprov21.hash, "\nexp: %v\ngot: %v", pprov11.hash, pprov21.hash)
}

func TestFanoutProviderHashableParams(t *testing.T) {
	r := require.New(t)

	pprov1M := newProcProviderMock()
	pprov2M := newProcProviderMock()
	defer pprov1M.AssertExpectations(t)
	defer pprov2M.AssertExpectations(t)

	pprov1M.On("HashableParams").Return(hashable.String("proc1"))
	pprov2M.On("HashableParams").Return(hashable.String("proc2"))

	p := NewFanoutProvider(
		pprov1M,
		pprov2M,
	)

	hp := p.HashableParams()
	r.Equal(
		hashable.Tagged("Fanout", hashable.UnorderedList(
			hashable.String("proc1"),
			hashable.String("proc2"),
		)),
		hp,
	)
}
