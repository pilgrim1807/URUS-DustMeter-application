package source

import (
	"context"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	cfact "urus.city/projects/hardware/engine/config/factory"
	"urus.city/projects/hardware/engine/config/parsed"
	ctu "urus.city/projects/hardware/engine/config/testutils"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/source"
)

func (s *SourceFactoryTestSuite) TestListAvailable() {
	r := s.Require()

	r.ElementsMatch(
		[]string{
			"debug::keyboard",
		},
		NewSourceFactory().ListAvailable(),
	)
}

func (s *SourceFactoryTestSuite) TestDebugKeyboardSource() {
	sourceM := newTestSource("abc")

	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[parsed.Unit]{
		{
			Name: "a-ok",

			Kind: "debug::keyboard",
			File: "testdata/debug_keyboard_valid.yaml",

			CreatorOn:      "NewDebugKeyboard",
			CreatorExpArgs: []any{},
			CreatorReturn: []any{
				sourceM,
				nil,
			},

			ExpRes: sourceM,
		},
	})
}

func TestSourceFactoryTestSuite(t *testing.T) {
	suite.Run(t, &SourceFactoryTestSuite{})
}

type SourceFactoryTestSuite struct {
	suite.Suite
	ft *ctu.FactoryTester[parsed.Unit, source.RunnableSource, *sourceCreatorMock]
}

func (s *SourceFactoryTestSuite) SetupTest() {
	s.ft = &ctu.FactoryTester[parsed.Unit, source.RunnableSource, *sourceCreatorMock]{
		MkFactory: func(pc *sourceCreatorMock) cfact.Factory[parsed.Unit, source.RunnableSource] {
			return newSourceFactoryWithSourceCreator(pc)
		},
		MkCreatorMock: func() *sourceCreatorMock {
			return &sourceCreatorMock{}
		},
	}
}

type sourceCreatorMock struct {
	mock.Mock
}

var _ sourceCreator = (*sourceCreatorMock)(nil)

func (m *sourceCreatorMock) NewDebugKeyboard() source.RunnableSource {
	args := m.Called()

	return args.Get(0).(source.RunnableSource)
}

type testSource struct {
	name string
}

func newTestSource(name string) *testSource {
	return &testSource{
		name: name,
	}
}

var _ source.RunnableSource = (*testSource)(nil)

func (*testSource) Run(context.Context) error {
	panic("unimplemented")
}

func (*testSource) Out() <-chan data.Values {
	panic("unimplemented")
}

func (*testSource) OutputChannels() []string {
	panic("unimplemented")
}
