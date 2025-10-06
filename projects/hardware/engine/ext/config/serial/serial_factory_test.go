package serial

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	vtu "urus.city/projects/hardware/common/go/validationx/test_utils"
	"urus.city/projects/hardware/common/adapters/serial"
	cfact "urus.city/projects/hardware/engine/config/factory"
	"urus.city/projects/hardware/engine/config/parsed"
	ctu "urus.city/projects/hardware/engine/config/testutils"
	"urus.city/projects/hardware/senders/mock"
)

func (s *SerialFactoryTestSuite) TestListAvailable() {
	r := s.Require()

	r.ElementsMatch(
		[]string{"serial"},
		NewSerialPortFactory().ListAvailable(),
	)
}

func (s *SerialFactoryTestSuite) TestSerial() {
	portM := serial.NewMock()

	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[parsed.Unit]{
		{
			Name: "a-ok",

			Kind: "serial",
			File: "serial_valid.yaml",

			CreatorOn: "NewSerial",
			CreatorExpArgs: []any{
				PortConfig{
					PortName:    "/dev/ttyS0",
					BaudRate:    serial.BaudRate1200,
					DataBits:    serial.DataBits8,
					StopBits:    serial.StopBits1,
					ParityMode:  serial.ParityModeNone,
					ReadTimeout: 1 * time.Second,
				},
			},
			CreatorReturn: []any{
				portM,
				nil,
			},

			ExpRes: portM,
		},
		{
			Name: "invalid params",

			Kind: "serial",
			File: "serial_invalid.yaml",

			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("port_name", "validation_required").
				PresentWithCode("baud_rate", "validation_required").
				PresentWithCode("data_bits", "validation_required").
				PresentWithCode("stop_bits", "validation_required").
				PresentWithCode("parity_mode", "validation_required"),
		},
	})
}

type SerialFactoryTestSuite struct {
	suite.Suite

	ft *ctu.FactoryTester[parsed.Unit, serial.Serial, *serialPortCreatorMock]
}

func (s *SerialFactoryTestSuite) SetupTest() {
	s.ft = &ctu.FactoryTester[parsed.Unit, serial.Serial, *serialPortCreatorMock]{
		TestDataPath: "testdata",

		MkFactory: func(spc *serialPortCreatorMock) cfact.Factory[parsed.Unit, serial.Serial] {
			return newSerialPortFactoryWithSerialPortCreator(spc)
		},

		MkCreatorMock: func() *serialPortCreatorMock {
			return &serialPortCreatorMock{}
		},
	}
}

type serialPortCreatorMock struct {
	mock.Mock
}

var _ serialPortCreator = (*serialPortCreatorMock)(nil)

func (m *serialPortCreatorMock) NewSerial(params PortConfig) (serial.Serial, error) {
	args := m.Called(params)
	return args.Get(0).(serial.Serial), args.Error(1)
}

func TestSerialFactoryTestSuite(t *testing.T) {
	suite.Run(t, &SerialFactoryTestSuite{})
}
