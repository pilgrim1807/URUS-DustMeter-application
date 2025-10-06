package processor

import (
	"context"
	"testing"

	"github.com/pkg/errors"
	"github.com/samber/lo"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/go/types/hashable"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

type procProviderMock struct {
	mock.Mock
}

func newProcProviderMock() *procProviderMock {
	return &procProviderMock{}
}

func (m *procProviderMock) HashableParams() hashable.Hashable {
	args := m.Called()
	return args.Get(0).(hashable.Hashable)
}

func (m *procProviderMock) NewProcessor(ktx Context) (Processor, []schema.ChannelWithSyncGroups, error) {
	args := m.Called(ktx)
	return args.Get(0).(Processor), args.Get(1).([]schema.ChannelWithSyncGroups), args.Error(2)
}

func (m *procProviderMock) Name() string {
	return "mock"
}

var _ Provider = (*procProviderMock)(nil)

type testProcessor struct {
	name string
}

var _ Processor = (*testProcessor)(nil)

func (*testProcessor) Process(context.Context, *data.ImmutableData) ([]*data.ImmutableData, error) {
	panic("unimplemented")
}

type testProvider struct {
	name         string
	hash         hashable.Hashable
	newProcError error
}

var _ Provider = (*testProvider)(nil)

func (p *testProvider) HashableParams() hashable.Hashable {
	return hashable.String(p.name)
}

func (p *testProvider) Name() string {
	return p.name
}

func (p *testProvider) NewProcessor(ktx Context) (Processor, []schema.ChannelWithSyncGroups, error) {
	if p.newProcError != nil {
		return nil, nil, p.newProcError
	}

	p.hash = ktx.PathHashable()
	return &testProcessor{name: p.name}, nil, nil
}

type providerNewProcessorCase struct {
	name     string
	provider Provider
	ktx      Context

	expProc     Processor
	expOutChema []schema.ChannelWithSyncGroups
	expErr      error
}

func testProvideNewProcessorCases(t *testing.T, cases []providerNewProcessorCase) {
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			proc, outSchema, err := tc.provider.NewProcessor(tc.ktx)
			if tc.expErr != nil {
				r.Error(err, "NewProcessor: expected an error")
				r.Equal(tc.expErr, errors.Cause(err), "NewProcessor: unexpected error kind")
				return
			}
			r.NoError(err, "NewProcessor: unexpected error")
			r.Equal(tc.expOutChema, outSchema, "NewProcessor: unexpected output schema")
			r.Equal(tc.expProc, proc, "NewProcessor: unexpected processor was built")
		})
	}
}

type aggrProviderMock struct {
	mock.Mock
}

func newAggrProviderMock() *aggrProviderMock {
	return &aggrProviderMock{}
}

func (m *aggrProviderMock) CheckSchema(inputSchema []schema.ChannelWithSyncGroups) ([]schema.ChannelWithSyncGroups, error) {
	args := m.Called(inputSchema)
	return args.Get(0).([]schema.ChannelWithSyncGroups), args.Error(1)
}

func (m *aggrProviderMock) HashableParams() hashable.Hashable {
	args := m.Called()
	return args.Get(0).(hashable.Hashable)
}

func (m *aggrProviderMock) NewAggregate() Aggregate {
	args := m.Called()
	return args.Get(0).(Aggregate)
}

func (m *aggrProviderMock) Name() string {
	return "mock"
}

func toMutData(ds []*data.ImmutableData) []data.Data {
	return lo.Map(ds, func(d *data.ImmutableData, _ int) data.Data {
		return d.ToMutable()
	})
}

func toImmutData(ds []data.Data) []*data.ImmutableData {
	return lo.Map(ds, func(d data.Data, _ int) *data.ImmutableData {
		return d.ToImmutable()
	})
}
