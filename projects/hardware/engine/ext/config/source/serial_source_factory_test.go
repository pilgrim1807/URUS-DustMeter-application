package source

import (
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	vtu "urus.city/projects/hardware/common/go/validationx/test_utils"
	"urus.city/projects/hardware/common/adapters/serial"
	cfact "urus.city/projects/hardware/engine/config/factory"
	ctu "urus.city/projects/hardware/engine/config/testutils"
	"urus.city/projects/hardware/engine/source"
)

func (s *SerialSourceFactoryTestSuite) TestListAvailable() {
	r := s.Require()

	r.ElementsMatch(
		[]string{
			"davis::vantage::pro",
			"davis::vantage::pro2",
			"davis::vantage::vue",
			"simcom::a7600e",
			"thingenix::onegas",
			"thingenix::fourgas",
			"thingenix::onegas::old",
			"thingenix::fourgas::old",
			"thingenix::dust",
			"thingenix::anemometer",
			"thingenix::gank4",
			"trolex::tx8005",
			"stab::1251",
			"stab::4151",
			"stab::8493",
			"cityair::dust",
			"urus::gas",
			"urus::pm",
			"epver::xtra1206n",
		},
		NewSerialSourceFactory().ListAvailable(),
	)
}

func (s *SerialSourceFactoryTestSuite) TestDavisVantage() {
	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[serial.Serial]{
		{
			Name: "davis pro",

			Kind: "davis::vantage::pro",
			File: "empty.yaml",

			Env: s.portM,

			CreatorOn: "NewDavisVantageProSensor",
			CreatorExpArgs: []any{
				s.portM,
			},
			CreatorReturn: []any{
				s.sourceM,
				nil,
			},

			ExpRes: s.sourceM,
		},
		{
			Name: "davis pro2",

			Kind: "davis::vantage::pro2",
			File: "empty.yaml",

			Env: s.portM,

			CreatorOn: "NewDavisVantagePro2Sensor",
			CreatorExpArgs: []any{
				s.portM,
			},
			CreatorReturn: []any{
				s.sourceM,
				nil,
			},

			ExpRes: s.sourceM,
		},
		{
			Name: "davis vue",

			Kind: "davis::vantage::vue",
			File: "empty.yaml",

			Env: s.portM,

			CreatorOn: "NewDavisVantagePro2Sensor",
			CreatorExpArgs: []any{
				s.portM,
			},
			CreatorReturn: []any{
				s.sourceM,
				nil,
			},

			ExpRes: s.sourceM,
		},
	})
}

func (s *SerialSourceFactoryTestSuite) TestSimcomA7600e() {
	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[serial.Serial]{
		{
			Name: "simcom A7600e",

			Kind: "simcom::a7600e",
			File: "empty.yaml",

			Env: s.portM,

			CreatorOn: "NewSimcomA7600eSensor",
			CreatorExpArgs: []any{
				s.portM,
			},
			CreatorReturn: []any{
				s.sourceM,
				nil,
			},

			ExpRes: s.sourceM,
		},
	})
}

func (s *SerialSourceFactoryTestSuite) TestThingenixOneGas() {
	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[serial.Serial]{
		{
			Name: "thingenix onegas",

			Kind: "thingenix::onegas",
			File: "empty.yaml",

			Env: s.portM,

			CreatorOn: "NewThingenixOneGasSensor",
			CreatorExpArgs: []any{
				s.portM,
				true,
			},
			CreatorReturn: []any{
				s.sourceM,
				nil,
			},

			ExpRes: s.sourceM,
		},
		{
			Name: "thingenix onegas old",

			Kind: "thingenix::onegas::old",
			File: "empty.yaml",

			Env: s.portM,

			CreatorOn: "NewThingenixOneGasSensor",
			CreatorExpArgs: []any{
				s.portM,
				false,
			},
			CreatorReturn: []any{
				s.sourceM,
				nil,
			},

			ExpRes: s.sourceM,
		},
	})
}

func (s *SerialSourceFactoryTestSuite) TestThingenixFourGas() {
	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[serial.Serial]{
		{
			Name: "thingenix fourgas",

			Kind: "thingenix::fourgas",
			File: "empty.yaml",

			Env: s.portM,

			CreatorOn: "NewThingenixFourGasSensor",
			CreatorExpArgs: []any{
				s.portM,
				true,
			},
			CreatorReturn: []any{
				s.sourceM,
				nil,
			},

			ExpRes: s.sourceM,
		},
		{
			Name: "thingenix fourgas old",

			Kind: "thingenix::fourgas::old",
			File: "empty.yaml",

			Env: s.portM,

			CreatorOn: "NewThingenixFourGasSensor",
			CreatorExpArgs: []any{
				s.portM,
				false,
			},
			CreatorReturn: []any{
				s.sourceM,
				nil,
			},

			ExpRes: s.sourceM,
		},
	})
}

func (s *SerialSourceFactoryTestSuite) TestThingenixDust() {
	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[serial.Serial]{
		{
			Name: "thingenix dust",

			Kind: "thingenix::dust",
			File: "empty.yaml",

			Env: s.portM,

			CreatorOn: "NewThingenixDustSensor",
			CreatorExpArgs: []any{
				s.portM,
			},
			CreatorReturn: []any{
				s.sourceM,
				nil,
			},

			ExpRes: s.sourceM,
		},
	})
}

func (s *SerialSourceFactoryTestSuite) TestThingenixAnemometer() {
	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[serial.Serial]{
		{
			Name: "thingenix anemometer",

			Kind: "thingenix::anemometer",
			File: "empty.yaml",

			Env: s.portM,

			CreatorOn: "NewThingenixAnemometerSensor",
			CreatorExpArgs: []any{
				s.portM,
				0,
			},
			CreatorReturn: []any{
				s.sourceM,
				nil,
			},

			ExpRes: s.sourceM,
		},
	})
}

func (s *SerialSourceFactoryTestSuite) TestThingenixGank4() {
	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[serial.Serial]{
		{
			Name: "thingenix gank4",

			Kind: "thingenix::gank4",
			File: "empty.yaml",

			Env: s.portM,

			CreatorOn: "NewThingenixGank4Sensor",
			CreatorExpArgs: []any{
				s.portM,
			},
			CreatorReturn: []any{
				s.sourceM,
				nil,
			},

			ExpRes: s.sourceM,
		},
	})
}

func (s *SerialSourceFactoryTestSuite) TestTrolexTX8005() {
	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[serial.Serial]{
		{
			Name: "a-ok",

			Kind: "trolex::tx8005",
			File: "modbus.yaml",

			Env: s.portM,

			CreatorOn: "NewTrolexTX8005Sensor",
			CreatorExpArgs: []any{
				s.portM,
				uint8(1),
			},
			CreatorReturn: []any{
				s.sourceM,
				nil,
			},

			ExpRes: s.sourceM,
		},
		{
			Name: "invalid params",

			Kind: "trolex::tx8005",
			File: "empty.yaml",

			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("modbus_server_id", "validation_required"),
		},
	})
}

func (s *SerialSourceFactoryTestSuite) TestStab1251() {
	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[serial.Serial]{
		{
			Name: "a-ok",

			Kind: "stab::1251",
			File: "modbus.yaml",

			Env: s.portM,

			CreatorOn: "NewStab1251Sensor",
			CreatorExpArgs: []any{
				s.portM,
				uint8(1),
			},
			CreatorReturn: []any{
				s.sourceM,
				nil,
			},

			ExpRes: s.sourceM,
		},
		{
			Name: "invalid params",

			Kind: "stab::1251",
			File: "empty.yaml",

			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("modbus_server_id", "validation_required"),
		},
	})
}

func (s *SerialSourceFactoryTestSuite) TestStab4151() {
	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[serial.Serial]{
		{
			Name: "a-ok",

			Kind: "stab::4151",
			File: "modbus.yaml",

			Env: s.portM,

			CreatorOn: "NewStab4151Sensor",
			CreatorExpArgs: []any{
				s.portM,
				uint8(1),
			},
			CreatorReturn: []any{
				s.sourceM,
				nil,
			},

			ExpRes: s.sourceM,
		},
		{
			Name: "invalid params",

			Kind: "stab::4151",
			File: "empty.yaml",

			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("modbus_server_id", "validation_required"),
		},
	})
}

func (s *SerialSourceFactoryTestSuite) TestStab8493() {
	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[serial.Serial]{
		{
			Name: "a-ok",

			Kind: "stab::8493",
			File: "modbus.yaml",

			Env: s.portM,

			CreatorOn: "NewStab8493Sensor",
			CreatorExpArgs: []any{
				s.portM,
				uint8(1),
			},
			CreatorReturn: []any{
				s.sourceM,
				nil,
			},

			ExpRes: s.sourceM,
		},
		{
			Name: "invalid params",

			Kind: "stab::8493",
			File: "empty.yaml",

			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("modbus_server_id", "validation_required"),
		},
	})
}

func (s *SerialSourceFactoryTestSuite) TestCityAirDust() {
	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[serial.Serial]{
		{
			Name: "a-ok",

			Kind: "cityair::dust",
			File: "cityair.yaml",

			Env: s.portM,

			CreatorOn: "NewCityAirDustSensor",
			CreatorExpArgs: []any{
				s.portM,
				"extended",
			},
			CreatorReturn: []any{
				s.sourceM,
				nil,
			},

			ExpRes: s.sourceM,
		},
	})
}

func (s *SerialSourceFactoryTestSuite) TestUrusGASSensor() {
	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[serial.Serial]{
		{
			Name: "a-ok",

			Kind: "urus::gas",
			File: "urus_gas.yaml",

			Env: s.portM,

			CreatorOn: "NewUrusGasSensor",
			CreatorExpArgs: []any{
				s.portM,
				uint8(1),
			},
			CreatorReturn: []any{
				s.sourceM,
				nil,
			},

			ExpRes: s.sourceM,
		},
		{
			Name: "invalid params",

			Kind: "urus::gas",
			File: "empty.yaml",

			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("modbus_server_id", "validation_required"),
		},
	})
}

func (s *SerialSourceFactoryTestSuite) TestUrusPMSensor() {
	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[serial.Serial]{
		{
			Name: "a-ok",

			Kind: "urus::pm",
			File: "modbus.yaml",

			Env: s.portM,

			CreatorOn: "NewUrusPMSensor",
			CreatorExpArgs: []any{
				s.portM,
				uint8(1),
			},
			CreatorReturn: []any{
				s.sourceM,
				nil,
			},

			ExpRes: s.sourceM,
		},
		{
			Name: "invalid params",

			Kind: "urus::pm",
			File: "empty.yaml",

			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("modbus_server_id", "validation_required"),
		},
	})
}

func TestSerialSourceFactoryTestSuite(t *testing.T) {
	suite.Run(t, &SerialSourceFactoryTestSuite{})
}

type SerialSourceFactoryTestSuite struct {
	suite.Suite

	ft      *ctu.FactoryTester[serial.Serial, source.PollableSource, *serialSourceCreatorMock]
	portM   *serial.Mock
	sourceM *source.Mock
}

func (s *SerialSourceFactoryTestSuite) SetupTest() {
	s.portM = serial.NewMock()
	s.sourceM = source.NewMock()

	s.ft = &ctu.FactoryTester[serial.Serial, source.PollableSource, *serialSourceCreatorMock]{
		TestDataPath: "testdata",

		MkFactory: func(pc *serialSourceCreatorMock) cfact.Factory[serial.Serial, source.PollableSource] {
			return newSerialSourceFactoryWithSourceCreator(pc)
		},

		MkCreatorMock: func() *serialSourceCreatorMock {
			return &serialSourceCreatorMock{}
		},
	}

}

type serialSourceCreatorMock struct {
	mock.Mock
}

var _ serialSourceCreator = (*serialSourceCreatorMock)(nil)

func (m *serialSourceCreatorMock) NewDavisVantageProSensor(port serial.Serial) (source.PollableSource, error) {
	args := m.Called(port)
	return args.Get(0).(source.PollableSource), args.Error(1)
}

func (m *serialSourceCreatorMock) NewDavisVantagePro2Sensor(port serial.Serial) (source.PollableSource, error) {
	args := m.Called(port)
	return args.Get(0).(source.PollableSource), args.Error(1)
}

func (m *serialSourceCreatorMock) NewSimcomA7600eSensor(port serial.Serial) (source.PollableSource, error) {
	args := m.Called(port)
	return args.Get(0).(source.PollableSource), args.Error(1)
}

func (m *serialSourceCreatorMock) NewThingenixOneGasSensor(port serial.Serial, ext bool) (source.PollableSource, error) {
	args := m.Called(port, ext)
	return args.Get(0).(source.PollableSource), args.Error(1)
}

func (m *serialSourceCreatorMock) NewThingenixFourGasSensor(port serial.Serial, ext bool) (source.PollableSource, error) {
	args := m.Called(port, ext)
	return args.Get(0).(source.PollableSource), args.Error(1)
}

func (m *serialSourceCreatorMock) NewThingenixDustSensor(port serial.Serial) (source.PollableSource, error) {
	args := m.Called(port)
	return args.Get(0).(source.PollableSource), args.Error(1)
}

func (m *serialSourceCreatorMock) NewThingenixAnemometerSensor(port serial.Serial, decoderVersion int) (source.PollableSource, error) {
	args := m.Called(port, decoderVersion)
	return args.Get(0).(source.PollableSource), args.Error(1)
}

func (m *serialSourceCreatorMock) NewThingenixGank4Sensor(port serial.Serial) (source.PollableSource, error) {
	args := m.Called(port)
	return args.Get(0).(source.PollableSource), args.Error(1)
}

func (m *serialSourceCreatorMock) NewTrolexTX8005Sensor(port serial.Serial, address uint8) (source.PollableSource, error) {
	args := m.Called(port, address)
	return args.Get(0).(source.PollableSource), args.Error(1)
}

func (m *serialSourceCreatorMock) NewStab1251Sensor(port serial.Serial, address uint8) (source.PollableSource, error) {
	args := m.Called(port, address)
	return args.Get(0).(source.PollableSource), args.Error(1)
}

func (m *serialSourceCreatorMock) NewStab4151Sensor(port serial.Serial, address uint8) (source.PollableSource, error) {
	args := m.Called(port, address)
	return args.Get(0).(source.PollableSource), args.Error(1)
}

func (m *serialSourceCreatorMock) NewStab8493Sensor(port serial.Serial, address uint8) (source.PollableSource, error) {
	args := m.Called(port, address)
	return args.Get(0).(source.PollableSource), args.Error(1)
}

func (m *serialSourceCreatorMock) NewCityAirDustSensor(port serial.Serial, mode string) (source.PollableSource, error) {
	args := m.Called(port, mode)
	return args.Get(0).(source.PollableSource), args.Error(1)
}

func (m *serialSourceCreatorMock) NewUrusPMSensor(port serial.Serial, address uint8) (source.PollableSource, error) {
	args := m.Called(port, address)
	return args.Get(0).(source.PollableSource), args.Error(1)
}

func (m *serialSourceCreatorMock) NewUrusGasSensor(port serial.Serial, address uint8) (source.PollableSource, error) {
	args := m.Called(port, address)
	return args.Get(0).(source.PollableSource), args.Error(1)
}

func (m *serialSourceCreatorMock) NewEpverXTRA1206NSensor(port serial.Serial, address uint8) (source.PollableSource, error) {
	args := m.Called(port, address)
	return args.Get(0).(source.PollableSource), args.Error(1)
}
