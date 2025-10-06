package processor

import (
	"context"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/mock"

	"urus.city/projects/hardware/engine/schema"
)

func TestTriggerProviderNewProcessor(t *testing.T) {
	ktx := NewContext(nil).
		WithSchema([]schema.ChannelWithSyncGroups{
			{Channel: "a", Groups: []schema.SyncGroup{"g1"}},
			{Channel: "b", Groups: []schema.SyncGroup{"g2"}},
			{Channel: "c", Groups: []schema.SyncGroup{"g2"}},
		})

	ctrlM := newsourceControllerMock()
	defer ctrlM.AssertExpectations(t)

	params := TriggerParams{
		ControlledSources: []SourceController{ctrlM},
		Channels:          []string{"a", "b", "c"},
		Duration:          17 * time.Millisecond,
	}

	testProvideNewProcessorCases(t, []providerNewProcessorCase{
		{
			name:     "a-ok",
			provider: lo.Must(NewTriggerProvider(params)),
			ktx:      ktx,

			expProc:     newTriggerProcessor(ktx, params),
			expOutChema: []schema.ChannelWithSyncGroups{},
		},
		// bad schema cases
		{
			name:     "bad schema",
			provider: lo.Must(NewTriggerProvider(params)),
			ktx: ktx.WithSchema([]schema.ChannelWithSyncGroups{
				{Channel: "b", Groups: []schema.SyncGroup{"g1"}},
				{Channel: "c", Groups: []schema.SyncGroup{"g2"}},
			}),

			expErr: &schema.CheckError{
				InputChannels: []schema.ChannelWithSyncGroups{
					{Channel: "b", Groups: []schema.SyncGroup{"g1"}},
					{Channel: "c", Groups: []schema.SyncGroup{"g2"}},
				},
				MissingChannels:   []schema.Channel{"a"},
				AmbiguousChannels: nil,
				UnsyncGroups:      nil,
			},
		},
	})
}

type sourceControllerMock struct {
	mock.Mock
}

var _ SourceController = (*sourceControllerMock)(nil)

func newsourceControllerMock() *sourceControllerMock {
	return &sourceControllerMock{}
}

func (m *sourceControllerMock) RunFor(_ context.Context, dt time.Duration) error {
	args := m.Called(dt)
	return args.Error(0)
}
