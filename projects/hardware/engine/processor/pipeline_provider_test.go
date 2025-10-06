package processor

import (
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/go/types/hashable"
	"urus.city/projects/hardware/engine/schema"
)

func TestPipelineProviderNewProcessor(t *testing.T) {
	pprov1M := newProcProviderMock()
	pprov2M := newProcProviderMock()
	defer pprov1M.AssertExpectations(t)
	defer pprov2M.AssertExpectations(t)

	prov := NewPipelineProvider(pprov1M, pprov2M)

	// NB: this is the initial pipeline schema
	pprov1InputSchema := []schema.ChannelWithSyncGroups{
		{Channel: "a", Groups: []schema.SyncGroup{"g1"}},
	}
	// NB: this is also prov 2's input schema
	pprov1OutputSchema := []schema.ChannelWithSyncGroups{
		{Channel: "b", Groups: []schema.SyncGroup{"g2"}},
	}
	// NB: this is the output pipeline schema
	pprov2OutputSchema := []schema.ChannelWithSyncGroups{
		{Channel: "c", Groups: []schema.SyncGroup{"g3"}},
	}

	ktx := NewContext(nil).
		WithSchema(pprov1InputSchema)

	pprov1M.On("HashableParams").Return(hashable.String("proc1"))
	pprov1M.
		On(
			"NewProcessor",
			ktx.
				WithSchema(pprov1InputSchema).
				AddTopologyPathStep("0:mock"),
		).
		Return(&testProcessor{"p1"}, pprov1OutputSchema, nil)

	pprov2M.On("HashableParams").Return(hashable.String("proc2"))
	pprov2M.
		On(
			"NewProcessor",
			ktx.
				AddTopologyPathStep("1:mock").
				WithSchema(pprov1OutputSchema).
				AddHashPathStep(hashable.OrderedList(
					hashable.String("proc1"),
				)),
		).
		Return(&testProcessor{"p2"}, pprov2OutputSchema, nil)

	testProvideNewProcessorCases(t, []providerNewProcessorCase{
		{
			name:     "ok",
			provider: prov,
			ktx: ktx.WithSchema([]schema.ChannelWithSyncGroups{
				{Channel: "a", Groups: []schema.SyncGroup{"g1"}},
			}),

			expProc: newPipelineProcessor(
				ktx,
				[]Processor{
					&testProcessor{"p1"},
					&testProcessor{"p2"},
				},
			),
			expOutChema: pprov2OutputSchema,
		},
	})
}

func TestPipelineProviderNewProcessorNested(t *testing.T) {
	r := require.New(t)

	pprov11 := &testProvider{name: "p1"}

	pprov21 := &testProvider{name: "p1"}
	pprov22 := &testProvider{name: "p2"}

	baseKtx := NewContext(nil)

	_, _, err := NewPipelineProvider(
		NewPipelineProvider(
			pprov11,
		),
	).NewProcessor(baseKtx)
	r.NoError(err)

	_, _, err = NewPipelineProvider(
		NewPipelineProvider(
			pprov21,
			pprov22,
		),
		// adding this one shouldn't affect the hashes paths of
		// the providers upstream in the pipeline
		&testProvider{name: "p333"},
	).NewProcessor(baseKtx)
	r.NoError(err)

	r.NotEqual(pprov21.hash, pprov22.hash, "\nexp: %v\ngot: %v", pprov21.hash, pprov22.hash)
	r.Equal(pprov11.hash, pprov21.hash, "\nexp: %v\ngot: %v", pprov11.hash, pprov21.hash)
}

func TestPipelineProviderHashableParams(t *testing.T) {
	r := require.New(t)

	pprov1M := newProcProviderMock()
	pprov2M := newProcProviderMock()
	defer pprov1M.AssertExpectations(t)
	defer pprov2M.AssertExpectations(t)

	pprov1M.On("HashableParams").Return(hashable.String("proc1"))
	pprov2M.On("HashableParams").Return(hashable.String("proc2"))

	p := NewPipelineProvider(
		pprov1M,
		pprov2M,
	)

	hp := p.HashableParams()
	r.Equal(
		hashable.Tagged("Pipeline", hashable.OrderedList(
			hashable.String("proc1"),
			hashable.String("proc2"),
		)),
		hp,
	)
}
