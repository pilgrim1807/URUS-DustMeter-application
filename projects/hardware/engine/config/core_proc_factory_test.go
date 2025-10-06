package config

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"urus.city/projects/hardware/common/go/types/hashable"
	th "urus.city/projects/hardware/common/go/types/time_helpers"
	vtu "urus.city/projects/hardware/common/go/validationx/test_utils"
	cfact "urus.city/projects/hardware/engine/config/factory"
	"urus.city/projects/hardware/engine/config/parsed"
	ctu "urus.city/projects/hardware/engine/config/testutils"
	extAggrs "urus.city/projects/hardware/engine/ext/config/aggregate"
	maggr "urus.city/projects/hardware/engine/ext/math/aggregate"
	"urus.city/projects/hardware/engine/processor"
	"urus.city/projects/hardware/engine/schema"
)

func (s *CoreProcFactoryTestSuite) TestListAvailable() {
	r := s.Require()

	r.ElementsMatch(
		[]string{
			"pipeline",
			"fanout",
			"shuffle",
			"window",
			"map",
			"filter",
			"test_processor",
		},
		newCoreProcFactory(
			newTestProcessorFactory(10*time.Millisecond),
			extAggrs.NewAggregateFactory(),
			10*time.Millisecond,
		).ListAvailable(),
	)
}

func (s *CoreProcFactoryTestSuite) TestProcCreation() {
	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[parsed.Unit]{
		// NB: pipeline and fanout are tested in the integration test,
		// it'd be hard to mock it here.

		{
			Name: "shuffle",

			Kind: "shuffle",
			File: "core_proc_factory/shuffle_valid.yaml",

			CreatorOn: "NewShuffle",
			CreatorExpArgs: []any{
				[]processor.ShuffleRule{
					{Channel: "a", As: "b"},
				},
			},
			CreatorReturn: []any{&testProvider{"shuffle"}, nil},
			ExpRes:        &testProvider{"shuffle"},
		},
		{
			Name: "window",

			Kind: "window",
			File: "core_proc_factory/window_valid.yaml",

			CreatorOn: "NewWindow",
			CreatorExpArgs: []any{
				th.WindowOfSize(10 * time.Second).WithOffset(-10 * time.Millisecond),
				lo.Must(maggr.NewMeanAggregateProvider(maggr.MeanParams{
					Channels: []maggr.MeanChannelConfig{
						{In: "a", Out: "b"},
					},
					MinSamples: 4,
				})),
			},
			CreatorReturn: []any{&testProvider{"window"}, nil},
			ExpRes:        &testProvider{"window"},
		},
		{
			Name: "map",

			Kind: "map",
			File: "core_proc_factory/map_valid.yaml",

			CreatorOn: "NewMap",
			CreatorExpArgs: []any{
				[]processor.ExprBinding{
					{
						OutputChannel: "x",
						ExprString:    "1 + 2",
					},
				},
			},
			CreatorReturn: []any{&testProvider{"map"}, nil},
			ExpRes:        &testProvider{"map"},
		},
		{
			Name: "filter",

			Kind: "filter",
			File: "core_proc_factory/filter_valid.yaml",

			CreatorOn: "NewFilter",
			CreatorExpArgs: []any{
				"2 + 2 == 4",
			},
			CreatorReturn: []any{&testProvider{"filter"}, nil},
			ExpRes:        &testProvider{"filter"},
		},
	})
}

func (s *CoreProcFactoryTestSuite) TestValidationErrors() {
	// NB:
	// - the valid cases are tested in the integration test and in
	//   `TestProcCreation``
	// - the error context is also tested in the integration test

	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[parsed.Unit]{
		{
			Name: "pipeline",

			Kind: "pipeline",
			File: "core_proc_factory/empty.yaml",

			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("children", "validation_required"),
		},
		{
			Name: "fanout",

			Kind: "fanout",
			File: "core_proc_factory/empty.yaml",

			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("children", "validation_required"),
		},
		{
			Name: "shuffle",

			Kind: "shuffle",
			File: "core_proc_factory/empty.yaml",

			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("channels", "validation_required"),
		},
		{
			Name: "window",

			Kind: "window",
			File: "core_proc_factory/window_invalid.yaml",

			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("size", "validation_min_greater_than_required").
				PresentWithCode("aggregate_kind", "validation_required"),
		},
		{
			Name: "map",

			Kind: "map",
			File: "core_proc_factory/empty.yaml",

			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("channels", "validation_required"),
		},
		{
			Name: "map channels",

			Kind: "map",
			File: "core_proc_factory/map_channels_invalid.yaml",

			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("channels.1.channel", "validation_required").
				PresentWithCode("channels.1.expression", "validation_required"),
		},
		{
			Name: "filter",

			Kind: "filter",
			File: "core_proc_factory/empty.yaml",

			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("predicate", "validation_required"),
		},
	})
}

func TestCoreProcFactoryTestSuite(t *testing.T) {
	suite.Run(t, &CoreProcFactoryTestSuite{})
}

type CoreProcFactoryTestSuite struct {
	suite.Suite
	ft *ctu.FactoryTester[parsed.Unit, processor.Provider, *coreProcCreatorMock]
}

func (s *CoreProcFactoryTestSuite) SetupTest() {
	s.ft = &ctu.FactoryTester[parsed.Unit, processor.Provider, *coreProcCreatorMock]{
		TestDataPath: "testdata",

		MkFactory: func(pcM *coreProcCreatorMock) cfact.Factory[parsed.Unit, processor.Provider] {
			return newCoreProcFactoryWithProcCreator(
				newTestProcessorFactory(10*time.Millisecond),
				extAggrs.NewAggregateFactory(),
				10*time.Millisecond,
				pcM,
			)
		},

		MkCreatorMock: func() *coreProcCreatorMock {
			return &coreProcCreatorMock{}
		},
	}
}

type coreProcCreatorMock struct {
	mock.Mock
}

var _ coreProcCreator = (*coreProcCreatorMock)(nil)

func (m *coreProcCreatorMock) NewFanout(provs ...processor.Provider) processor.Provider {
	args := m.Called(provs)
	return args.Get(0).(processor.Provider)
}

func (m *coreProcCreatorMock) NewPipeline(provs ...processor.Provider) processor.Provider {
	args := m.Called(provs)
	return args.Get(0).(processor.Provider)
}

func (m *coreProcCreatorMock) NewWindow(wnd th.Window, ap processor.AggregateProvider) processor.Provider {
	args := m.Called(wnd, ap)
	return args.Get(0).(processor.Provider)
}

func (m *coreProcCreatorMock) NewShuffle(rules ...processor.ShuffleRule) processor.Provider {
	args := m.Called(rules)
	return args.Get(0).(processor.Provider)
}

func (m *coreProcCreatorMock) NewMap(exprBindings []processor.ExprBinding) (processor.Provider, error) {
	args := m.Called(exprBindings)
	return args.Get(0).(processor.Provider), args.Error(1)
}

func (m *coreProcCreatorMock) NewFilter(predExpr string) (processor.Provider, error) {
	args := m.Called(predExpr)
	return args.Get(0).(processor.Provider), args.Error(1)
}

type testProvider struct {
	name string
}

var _ processor.Provider = (*testProvider)(nil)

// HashableParams implements processor.Provider.
func (*testProvider) HashableParams() hashable.Hashable {
	panic("unimplemented")
}

// Name implements processor.Provider.
func (*testProvider) Name() string {
	panic("unimplemented")
}

// NewProcessor implements processor.Provider.
func (*testProvider) NewProcessor(processor.Context) (processor.Processor, []schema.ChannelWithSyncGroups, error) {
	panic("unimplemented")
}
