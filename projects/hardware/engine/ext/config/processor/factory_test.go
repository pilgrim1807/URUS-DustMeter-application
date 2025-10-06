package processor

import (
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	th "urus.city/projects/hardware/common/go/types/time_helpers"
	vtu "urus.city/projects/hardware/common/go/validationx/test_utils"
	cfact "urus.city/projects/hardware/engine/config/factory"
	"urus.city/projects/hardware/engine/config/parsed"
	ctu "urus.city/projects/hardware/engine/config/testutils"
	eproc "urus.city/projects/hardware/engine/ext/ecology/processor"
	mproc "urus.city/projects/hardware/engine/ext/math/processor"
	"urus.city/projects/hardware/engine/processor"
	rtu "urus.city/projects/hardware/engine/testutils"
)

func (s *ProcFactoryTestSuite) TestListAvailable() {
	r := s.Require()

	r.ElementsMatch(
		[]string{
			"math::cartesian_to_polar",
			"math::polar_to_cartesian",
			"eco::wind_avg",
			"eco::ppm_to_mgm3",
			"debug::peek",
		},
		NewProcessorFactory(10*time.Millisecond).ListAvailable(),
	)
}

func (s *ProcFactoryTestSuite) TestCartesianToPolar() {
	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[parsed.Unit]{
		{
			Name: "a-ok",

			Kind: "math::cartesian_to_polar",
			File: "math_cartesian_to_polar_valid.yaml",

			CreatorOn: "NewCartesianToPolar",
			CreatorExpArgs: []any{
				mproc.CartesianToPolarParams{
					InChannelU:          "some_u",
					InChannelV:          "some_v",
					OutChannelAngleDeg:  "some_angle",
					OutChannelMagnitude: "some_magnitude",
				},
			},
			CreatorReturn: []any{
				rtu.NewTestProcessorProvider("abc"),
				nil,
			},

			ExpRes: rtu.NewTestProcessorProvider("abc"),
		},
		{
			Name: "invalid params",

			Kind: "math::cartesian_to_polar",
			File: "math_cartesian_to_polar_invalid.yaml",

			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("in_channel_u", "validation_required").
				PresentWithCode("in_channel_v", "validation_required").
				PresentWithCode("out_channel_angle_deg", "validation_required").
				PresentWithCode("out_channel_magnitude", "validation_required"),
		},
	})
}

func (s *ProcFactoryTestSuite) TestPolarToCartesian() {
	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[parsed.Unit]{
		{
			Name: "a-ok",

			Kind: "math::polar_to_cartesian",
			File: "math_polar_to_cartesian_valid.yaml",

			CreatorOn: "NewPolarToCartesian",
			CreatorExpArgs: []any{
				mproc.PolarToCartesianParams{
					InChannelAngleDeg:  "some_angle",
					InChannelMagnitude: "some_magnitude",
					OutChannelU:        "some_u",
					OutChannelV:        "some_v",
				},
			},
			CreatorReturn: []any{
				rtu.NewTestProcessorProvider("abc"),
				nil,
			},

			ExpRes: rtu.NewTestProcessorProvider("abc"),
		},
		{
			Name: "invalid params",

			Kind: "math::polar_to_cartesian",
			File: "math_polar_to_cartesian_invalid.yaml",

			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("in_channel_angle_deg", "validation_required").
				PresentWithCode("in_channel_magnitude", "validation_required").
				PresentWithCode("out_channel_u", "validation_required").
				PresentWithCode("out_channel_v", "validation_required"),
		},
	})
}

func (s *ProcFactoryTestSuite) TestWindAvg() {
	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[parsed.Unit]{
		{
			Name: "a-ok",

			Kind: "eco::wind_avg",
			File: "eco_wind_avg_valid.yaml",

			CreatorOn: "NewWindAvg",
			CreatorExpArgs: []any{
				eproc.WindAvgParams{
					InChannelAngleDeg:  "some_angle_in",
					InChannelMagnitude: "some_magnitude_in",
					Window: th.WindowOfSize(5 * time.Second).
						WithOffset(-10 * time.Millisecond),
					WindowMinSamples:    3,
					OutChannelAngleDeg:  "some_angle_out",
					OutChannelMagnitude: "some_magnitude_out",
				},
			},
			CreatorReturn: []any{
				rtu.NewTestProcessorProvider("abc"),
				nil,
			},

			ExpRes: rtu.NewTestProcessorProvider("abc"),
		},
		{
			Name: "invalid params",

			Kind: "eco::wind_avg",
			File: "eco_wind_avg_invalid.yaml",

			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("in_channel_angle_deg", "validation_required").
				PresentWithCode("in_channel_magnitude", "validation_required").
				PresentWithCode("window_size", "validation_min_greater_than_required").
				PresentWithCode("window_min_samples", "validation_min_greater_equal_than_required").
				PresentWithCode("out_channel_angle_deg", "validation_required").
				PresentWithCode("out_channel_magnitude", "validation_required"),
		},
	})
}

func (s *ProcFactoryTestSuite) TestDebugPeek() {
	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[parsed.Unit]{
		{
			Name: "a-ok",

			Kind: "debug::peek",
			File: "debug_peek_valid.yaml",

			CreatorOn:      "NewDebugPeek",
			CreatorExpArgs: []any{},
			CreatorReturn: []any{
				rtu.NewTestProcessorProvider("abc"),
				nil,
			},

			ExpRes: rtu.NewTestProcessorProvider("abc"),
		},
	})
}

func TestProcFactoryTestSuite(t *testing.T) {
	suite.Run(t, &ProcFactoryTestSuite{})
}

type ProcFactoryTestSuite struct {
	suite.Suite
	ft *ctu.FactoryTester[parsed.Unit, processor.Provider, *procCreatorMock]
}

func (s *ProcFactoryTestSuite) SetupTest() {
	s.ft = &ctu.FactoryTester[parsed.Unit, processor.Provider, *procCreatorMock]{
		TestDataPath: "testdata",

		MkFactory: func(pc *procCreatorMock) cfact.Factory[parsed.Unit, processor.Provider] {
			return newProcFactoryWithProcCreator(10*time.Millisecond, pc)
		},

		MkCreatorMock: func() *procCreatorMock {
			return &procCreatorMock{}
		},
	}
}

type procCreatorMock struct {
	mock.Mock
}

var _ procCreator = (*procCreatorMock)(nil)

func (m *procCreatorMock) NewCartesianToPolar(params mproc.CartesianToPolarParams) (processor.Provider, error) {
	args := m.Called(params)

	return args.Get(0).(processor.Provider), args.Error(1)
}

func (m *procCreatorMock) NewPolarToCartesian(params mproc.PolarToCartesianParams) (processor.Provider, error) {
	args := m.Called(params)

	return args.Get(0).(processor.Provider), args.Error(1)
}

func (m *procCreatorMock) NewWindAvg(params eproc.WindAvgParams) (processor.Provider, error) {
	args := m.Called(params)

	return args.Get(0).(processor.Provider), args.Error(1)
}

func (m *procCreatorMock) NewPPMToMgM3(params eproc.PPMToMgM3Params) (processor.Provider, error) {
	args := m.Called(params)

	return args.Get(0).(processor.Provider), args.Error(1)
}

func (m *procCreatorMock) NewDebugPeek() processor.Provider {
	args := m.Called()

	return args.Get(0).(processor.Provider)
}
