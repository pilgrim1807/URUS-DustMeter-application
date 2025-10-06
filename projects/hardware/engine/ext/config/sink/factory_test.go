package sink

import (
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	vtu "urus.city/projects/hardware/common/go/validationx/test_utils"
	cfact "urus.city/projects/hardware/engine/config/factory"
	"urus.city/projects/hardware/engine/config/parsed"
	ctu "urus.city/projects/hardware/engine/config/testutils"
	"urus.city/projects/hardware/engine/ext/sink"
	"urus.city/projects/hardware/engine/processor"
)

func (s *SinkFactoryTestSuite) TestListAvailable() {
	r := s.Require()

	r.ElementsMatch(
		[]string{
			"thingenix::json",
			"debug::peek",
		},
		NewSinkFactory().ListAvailable(),
	)
}

func (s *SinkFactoryTestSuite) TestThingenixSink() {
	sinkM := sink.NewMock()

	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[parsed.Unit]{
		{
			Name: "a-ok",

			Kind: "thingenix::json",
			File: "sink_thingenix_valid.yaml",

			CreatorOn: "NewThingenixSink",
			CreatorExpArgs: []any{
				sink.ThingenixSinkParams{
					Endpoint:         "http://expample.com/api",
					Token:            "SECRET_TOKEN",
					DeviceExtID:      "some_id",
					Context:          "some_context",
					LatitudeChannel:  "ch_lat",
					LongitudeChannel: "ch_lon",
				},
			},
			CreatorReturn: []any{
				sinkM,
				nil,
			},
			ExpRes: sinkM,
		},
		{
			Name: "invalid params",

			Kind: "thingenix::json",
			File: "sink_thingenix_invalid.yaml",

			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("endpoint", "validation_required").
				PresentWithCode("token", "validation_required").
				PresentWithCode("device_ext_id", "validation_required").
				PresentWithCode("context", "validation_required").
				PresentWithCode("latitude_channel", "validation_required").
				PresentWithCode("longitude_channel", "validation_required"),
		},
		{
			Name: "invalid URL",

			Kind: "thingenix::json",
			File: "sink_thingenix_invalid_url.yaml",

			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("endpoint", "validation_is_url"),
		},
	})
}

func (s *SinkFactoryTestSuite) TestDebugPeekSink() {
	sinkM := sink.NewMock()

	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[parsed.Unit]{
		{
			Name: "a-ok",

			Kind: "debug::peek",
			File: "sink_debug_peek_valid.yaml",

			CreatorOn:      "NewDebugPeek",
			CreatorExpArgs: []any{},
			CreatorReturn: []any{
				sinkM,
				nil,
			},

			ExpRes: sinkM,
		},
	})
}

func TestSinkFactoryTestSuite(t *testing.T) {
	suite.Run(t, &SinkFactoryTestSuite{})
}

type SinkFactoryTestSuite struct {
	suite.Suite

	ft *ctu.FactoryTester[parsed.Unit, processor.Sink, *sinkCreatorMock]
}

func (s *SinkFactoryTestSuite) SetupTest() {
	s.ft = &ctu.FactoryTester[parsed.Unit, processor.Sink, *sinkCreatorMock]{
		TestDataPath: "testdata",

		MkFactory: func(sc *sinkCreatorMock) cfact.Factory[parsed.Unit, processor.Sink] {
			return newSinkFactoryWithCreator(sc)
		},

		MkCreatorMock: func() *sinkCreatorMock {
			return &sinkCreatorMock{}
		},
	}
}

type sinkCreatorMock struct {
	mock.Mock
}

var _ sinkCreator = (*sinkCreatorMock)(nil)

func (m *sinkCreatorMock) NewThingenixSink(params sink.ThingenixSinkParams) (processor.Sink, error) {
	args := m.Called(params)

	return args.Get(0).(processor.Sink), args.Error(1)
}

func (m *sinkCreatorMock) NewDebugPeek() processor.Sink {
	args := m.Called()

	return args.Get(0).(processor.Sink)
}
