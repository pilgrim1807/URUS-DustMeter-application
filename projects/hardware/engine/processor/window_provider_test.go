package processor

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/go/types/hashable"
	th "urus.city/projects/hardware/common/go/types/time_helpers"
	"urus.city/projects/hardware/engine/schema"
)

func TestWindowProviderNewProcessor(t *testing.T) {
	apM := newAggrProviderMock()
	defer apM.AssertExpectations(t)

	apM.On("HashableParams").Return(hashable.String("abc"))
	apM.
		On("CheckSchema", []schema.ChannelWithSyncGroups{
			{Channel: "a", Groups: []schema.SyncGroup{"g1"}},
			{Channel: "b", Groups: []schema.SyncGroup{"g2"}},
		}).
		Return([]schema.ChannelWithSyncGroups{
			{Channel: "c", Groups: []schema.SyncGroup{"g3"}},
			{Channel: "d", Groups: []schema.SyncGroup{"g4"}},
		}, nil)

	outGroup := uuid.NewString()

	prov := newProviderWithGroupGen(
		th.WindowOfSize(10*time.Second),
		apM,
		func() string { return outGroup },
	)

	ktx := NewContext(nil).
		WithSchema([]schema.ChannelWithSyncGroups{
			{Channel: "a", Groups: []schema.SyncGroup{"g1"}},
			{Channel: "b", Groups: []schema.SyncGroup{"g2"}},
		})

	testProvideNewProcessorCases(t, []providerNewProcessorCase{
		{
			name:     "ok",
			provider: prov,
			ktx:      ktx,

			expProc: lo.Must(newWindowProcessor(
				ktx.AddHashPathStep(prov.HashableParams()),
				th.WindowOfSize(10*time.Second), apM),
			),
			expOutChema: []schema.ChannelWithSyncGroups{
				{Channel: "c", Groups: []schema.SyncGroup{outGroup}},
				{Channel: "d", Groups: []schema.SyncGroup{outGroup}},
			},
		},
	})
}

func TestWindowProviderHashableParams(t *testing.T) {
	r := require.New(t)

	apM := newAggrProviderMock()
	defer apM.AssertExpectations(t)

	apM.On("HashableParams").Return(hashable.String("aggr_params"))

	p := NewWindowProvider(th.WindowOfSize(10*time.Second).WithOffset(-1*time.Second), apM)

	r.Equal(
		hashable.Tagged("Window", hashable.Map{
			"window_size":   hashable.Number(10 * time.Second),
			"window_offset": hashable.Number(-1 * time.Second),
			"aggregate":     hashable.String("aggr_params"),
		}),
		p.HashableParams(),
	)
}
