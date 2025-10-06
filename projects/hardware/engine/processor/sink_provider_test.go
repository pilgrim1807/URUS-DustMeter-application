package processor

import (
	"context"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/go/types/hashable"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

func TestSinkProviderNewProcessor(t *testing.T) {
	sinkM := newSinkMock()
	defer sinkM.AssertExpectations(t)
	prov := NewSinkProvider(sinkM)

	inSchema := []schema.ChannelWithSyncGroups{
		{Channel: "a"},
	}

	sinkM.On("CheckSchema", inSchema).Return(nil)

	testProvideNewProcessorCases(t, []providerNewProcessorCase{
		{
			name:     "a-ok",
			provider: prov,
			ktx:      NewContext(nil).WithSchema(inSchema),

			expProc:     newSinkProcessor(sinkM),
			expOutChema: nil,
		},
	})
}

func TestSinkProviderHashableParams(t *testing.T) {
	r := require.New(t)

	sinkM := newSinkMock()
	defer sinkM.AssertExpectations(t)

	prov := NewSinkProvider(sinkM)

	r.Equal(
		hashable.Unit(),
		prov.HashableParams(),
	)
}

type sinkMock struct {
	mock.Mock
}

var _ Sink = (*sinkMock)(nil)

func newSinkMock() *sinkMock {
	return &sinkMock{}
}

func (m *sinkMock) Process(_ context.Context, d *data.ImmutableData) error {
	args := m.Called(d)

	return args.Error(0)
}

func (m *sinkMock) CheckSchema(inputSchema []schema.ChannelWithSyncGroups) error {
	args := m.Called(inputSchema)

	return args.Error(0)
}
