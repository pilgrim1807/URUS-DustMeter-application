package config

import (
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	vtu "urus.city/projects/hardware/common/go/validationx/test_utils"
	cfact "urus.city/projects/hardware/engine/config/factory"
	"urus.city/projects/hardware/engine/config/parsed"
	ctu "urus.city/projects/hardware/engine/config/testutils"
	"urus.city/projects/hardware/engine/source"
)

func (s *CoreSourceFactoryTestSuite) TestListAvailable() {
	r := s.Require()

	r.ElementsMatch(
		[]string{
			"poller",
			"test_active_source",
		},
		NewCoreSourceFactory(
			newTestSourceFactory(),
			newTestPollableSourceFactory(),
		).ListAvailable(),
	)
}

func (s *CoreSourceFactoryTestSuite) TestValidationErrors() {
	// NB:
	// - the valid cases are tested in the integration test
	// - the error context is also tested there

	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[parsed.Unit]{
		{
			Name: "poller",

			Kind: "poller",
			File: "core_source_factory/poller_invalid.yaml",

			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("poll_interval", "validation_min_greater_than_required").
				PresentWithCode("sources", "validation_required"),
		},
	})
}

func TestCoreSourceFactoryTestSuite(t *testing.T) {
	suite.Run(t, &CoreSourceFactoryTestSuite{})
}

type CoreSourceFactoryTestSuite struct {
	suite.Suite
	ft *ctu.FactoryTester[parsed.Unit, source.RunnableSource, *mock.Mock]
}

func (s *CoreSourceFactoryTestSuite) SetupTest() {
	s.ft = &ctu.FactoryTester[parsed.Unit, source.RunnableSource, *mock.Mock]{
		TestDataPath: "testdata",

		MkFactory: func(*mock.Mock) cfact.Factory[parsed.Unit, source.RunnableSource] {
			return NewCoreSourceFactory(
				newTestSourceFactory(),
				newTestPollableSourceFactory(),
			)
		},

		MkCreatorMock: func() *mock.Mock {
			return &mock.Mock{}
		},
	}
}
