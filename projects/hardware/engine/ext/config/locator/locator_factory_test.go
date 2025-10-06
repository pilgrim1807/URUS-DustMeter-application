package locator

import (
	"testing"

	"github.com/stretchr/testify/suite"

	vtu "urus.city/projects/hardware/common/go/validationx/test_utils"
	"urus.city/projects/hardware/common/adapters/serial"
	cfact "urus.city/projects/hardware/engine/config/factory"
	"urus.city/projects/hardware/engine/config/parsed"
	ctu "urus.city/projects/hardware/engine/config/testutils"
	"urus.city/projects/hardware/locators"
	"urus.city/projects/hardware/locators/mock"
)

func (s *locatorFactoryTestSuite) TestListAvailable() {
	s.Require().ElementsMatch(
		[]string{
			"static",
			"gps",
		},
		NewLocatorFactory(nil).ListAvailable(),
	)
}

func (s *locatorFactoryTestSuite) TestStatic() {
	locatorM := mock.New()

	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[parsed.Unit]{
		{
			Name: "a-ok",

			Kind:   "static",
			File:   "static_valid.yaml",
			ExpRes: locatorM,

			CreatorOn: "NewStatic",
			CreatorExpArgs: []any{
				55.84679500000001,
				37.65640166666667,
			},
			CreatorReturn: []any{
				locatorM,
				nil,
			},
		},
		{
			Name: "empty config",

			Kind: "static",
			File: "static_empty.yaml",

			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("latitude", "validation_required").
				PresentWithCode("longitude", "validation_required"),
		},
		{
			Name: "invalid coords",

			Kind: "static",
			File: "static_invalid.yaml",

			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("latitude", "validation_max_less_equal_than_required").
				PresentWithCode("longitude", "validation_max_less_equal_than_required"),
		},
	})
}

func (s *locatorFactoryTestSuite) TestGPS() {
	locatorM := mock.New()

	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[parsed.Unit]{
		{
			Name: "a-ok",

			Kind:   "gps",
			File:   "gps_valid.yaml",
			ExpRes: locatorM,

			CreatorOn: "NewGPS",
			CreatorExpArgs: []any{
				s.portM,
			},
			CreatorReturn: []any{
				locatorM,
				nil,
			},
		},
		{
			Name: "empty config",

			Kind: "gps",
			File: "gps_empty.yaml",

			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("port_name", "validation_required"),
		},
	})
}

type locatorFactoryTestSuite struct {
	suite.Suite

	ft      *ctu.FactoryTester[parsed.Unit, locators.Locator, *locatorCreatorMock]
	portM   *serial.Mock
	portmap map[string]serial.Serial
}

func (s *locatorFactoryTestSuite) SetupTest() {
	s.portM = serial.NewMock()
	s.portmap = map[string]serial.Serial{
		"ttyTEST": s.portM,
	}

	s.ft = &ctu.FactoryTester[parsed.Unit, locators.Locator, *locatorCreatorMock]{
		TestDataPath: "testdata",

		MkFactory: func(lc *locatorCreatorMock) cfact.Factory[parsed.Unit, locators.Locator] {
			return newLocatorFactoryWithLocatorCreator(s.portmap, lc)
		},

		MkCreatorMock: func() *locatorCreatorMock {
			return &locatorCreatorMock{}
		},
	}
}

type locatorCreatorMock struct {
	mock.Mock
}

var _ locatorCreator = (*locatorCreatorMock)(nil)

func (m *locatorCreatorMock) NewStatic(lat, lon float64) (locators.Locator, error) {
	args := m.Called(lat, lon)
	return args.Get(0).(locators.Locator), args.Error(1)
}

func (m *locatorCreatorMock) NewGPS(port serial.Serial) (locators.Locator, error) {
	args := m.Called(port)
	return args.Get(0).(locators.Locator), args.Error(1)
}

func TestLocatorFactoryTestSuite(t *testing.T) {
	suite.Run(t, &locatorFactoryTestSuite{})
}
