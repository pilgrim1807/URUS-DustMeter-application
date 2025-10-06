package aggregate

import (
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	vtu "urus.city/projects/hardware/common/go/validationx/test_utils"
	cfact "urus.city/projects/hardware/engine/config/factory"
	"urus.city/projects/hardware/engine/config/parsed"
	ctu "urus.city/projects/hardware/engine/config/testutils"
	maggr "urus.city/projects/hardware/engine/ext/math/aggregate"
	"urus.city/projects/hardware/engine/processor"
	rtu "urus.city/projects/hardware/engine/testutils"
)

func (s *AggregateFactoryTestSuite) TestListAvailable() {
	r := s.Require()

	r.ElementsMatch(
		[]string{
			"math::mean",
			"math::minmax",
		},
		NewAggregateFactory().ListAvailable(),
	)
}

func (s *AggregateFactoryTestSuite) TestMean() {
	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[parsed.Unit]{
		{
			Name: "a-ok",

			Kind: "math::mean",
			File: "math_mean_valid.yaml",

			CreatorOn: "NewMean",
			CreatorExpArgs: []any{
				maggr.MeanParams{
					MinSamples: 1,
					Channels: []maggr.MeanChannelConfig{
						{In: "some_in", Out: "some_out"},
					},
				},
			},
			CreatorReturn: []any{
				rtu.NewTestAggregateProvider("abc"),
				nil,
			},

			ExpRes: rtu.NewTestAggregateProvider("abc"),
		},
		{
			Name: "invalid params",

			Kind: "math::mean",
			File: "math_mean_invalid.yaml",

			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("min_samples", "validation_min_greater_equal_than_required").
				PresentWithCode("channels.0.in", "validation_required").
				PresentWithCode("channels.0.out", "validation_required"),
		},
	})
}

func (s *AggregateFactoryTestSuite) TestMinMax() {
	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[parsed.Unit]{
		{
			Name: "a-ok",

			Kind: "math::minmax",
			File: "math_minmax_valid.yaml",

			CreatorOn: "NewMinMax",
			CreatorExpArgs: []any{
				maggr.MinMaxParams{
					Channels: []maggr.MinMaxChannelConfig{
						{In: "some_in", OutMin: "min_out", OutMax: "max_out"},
					},
				},
			},
			CreatorReturn: []any{
				rtu.NewTestAggregateProvider("abc"),
				nil,
			},

			ExpRes: rtu.NewTestAggregateProvider("abc"),
		},
		{
			Name: "invalid params",

			Kind: "math::minmax",
			File: "math_minmax_invalid.yaml",

			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("channels.0.in", "validation_required").
				PresentWithCode("channels.0.out_min", "validation_required").
				PresentWithCode("channels.0.out_max", "validation_required"),
		},
	})
}

func TestAggregateFactoryTestSuite(t *testing.T) {
	suite.Run(t, &AggregateFactoryTestSuite{})
}

type AggregateFactoryTestSuite struct {
	suite.Suite
	ft *ctu.FactoryTester[parsed.Unit, processor.AggregateProvider, *aggrCreatorMock]
}

func (s *AggregateFactoryTestSuite) SetupTest() {
	s.ft = &ctu.FactoryTester[parsed.Unit, processor.AggregateProvider, *aggrCreatorMock]{
		TestDataPath: "testdata",

		MkFactory: func(pc *aggrCreatorMock) cfact.Factory[parsed.Unit, processor.AggregateProvider] {
			return newAggrFactoryWithAggrCreator(pc)
		},

		MkCreatorMock: func() *aggrCreatorMock {
			return &aggrCreatorMock{}
		},
	}
}

type aggrCreatorMock struct {
	mock.Mock
}

var _ aggrCreator = (*aggrCreatorMock)(nil)

func (m *aggrCreatorMock) NewMean(params maggr.MeanParams) (processor.AggregateProvider, error) {
	args := m.Called(params)

	return args.Get(0).(processor.AggregateProvider), args.Error(1)
}

func (m *aggrCreatorMock) NewMinMax(params maggr.MinMaxParams) (processor.AggregateProvider, error) {
	args := m.Called(params)

	return args.Get(0).(processor.AggregateProvider), args.Error(1)
}
