package source

import (
	"context"
	"errors"
	"testing"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/shirou/gopsutil/v3/load"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"gopkg.in/yaml.v3"

	g "urus.city/projects/hardware/common/go/generics"
	vtu "urus.city/projects/hardware/common/go/validationx/test_utils"
	"urus.city/projects/hardware/common/adapters/serial"
	cfact "urus.city/projects/hardware/engine/config/factory"
	"urus.city/projects/hardware/engine/config/parsed"
	ctu "urus.city/projects/hardware/engine/config/testutils"
	ps "urus.city/projects/hardware/engine/ext/config/source/pollable_sources"
	"urus.city/projects/hardware/engine/ext/config/source/sensor/dummy"
	thermoSource "urus.city/projects/hardware/engine/ext/source/thermo"
	"urus.city/projects/hardware/engine/source"
	"urus.city/projects/hardware/sensors/linux/cpu"
	"urus.city/projects/hardware/sensors/mastech/ms6701"
	"urus.city/projects/hardware/wirenboard/gpio"
)

func (s *PollableSourceFactoryTestSuite) TestListAvailable() {
	s.Run("without any options", func() {
		r := s.Require()

		r.ElementsMatch(
			[]string{
				"generator::static",
				"generator::random",
				"linux::memory",
				"linux::temperature",
				"linux::battery",
				"linux::network",
				"linux::disk",
				"linux::adc",
				"serial",
				"gpio::input",
				"w1::thermometer",
				"delay",
				"benetech::gm1356",
			},
			NewPollableSourceFactory(
				s.portmap,
				s.spFactoryMock,
				s.gpioMock,
				s.thermometers,
			).ListAvailable(),
		)
	})

	s.Run("with device proxy source provider", func() {
		r := s.Require()

		r.ElementsMatch(
			[]string{
				"generator::static",
				"generator::random",
				"linux::memory",
				"linux::temperature",
				"linux::battery",
				"linux::network",
				"linux::disk",
				"linux::adc",
				"serial",
				"proxy",
				"gpio::input",
				"w1::thermometer",
				"delay",
				"benetech::gm1356",
			},
			NewPollableSourceFactory(
				s.portmap,
				s.spFactoryMock,
				s.gpioMock,
				s.thermometers,
				WithDeviceProxySourceProvider(&deviceProxySourceProviderMock{}),
			).ListAvailable(),
		)
	})

	s.Run("with thermo client", func() {
		r := s.Require()

		r.ElementsMatch(
			[]string{
				"generator::static",
				"generator::random",
				"linux::memory",
				"linux::temperature",
				"linux::battery",
				"linux::network",
				"linux::disk",
				"linux::adc",
				"serial",
				"gpio::input",
				"w1::thermometer",
				"delay",
				"thermo::heater",
				"benetech::gm1356",
			},
			NewPollableSourceFactory(
				s.portmap,
				s.spFactoryMock,
				s.gpioMock,
				s.thermometers,
				WithThermoClient(&thermoSourceClientMock{}),
			).ListAvailable(),
		)
	})

	s.Run("with adc input provider", func() {
		r := s.Require()

		r.ElementsMatch(
			[]string{
				"generator::static",
				"generator::random",
				"linux::memory",
				"linux::temperature",
				"linux::battery",
				"linux::network",
				"linux::disk",
				"linux::adc",
				"serial",
				"gpio::input",
				"w1::thermometer",
				"delay",
				"mastech::ms6701",
				"benetech::gm1356",
			},
			NewPollableSourceFactory(
				s.portmap,
				s.spFactoryMock,
				s.gpioMock,
				s.thermometers,
				WithADCInputProvider(&adcInputProviderMock{}),
			).ListAvailable(),
		)
	})

	s.Run("with cpu stats provider", func() {
		r := s.Require()

		r.ElementsMatch(
			[]string{
				"generator::static",
				"generator::random",
				"linux::memory",
				"linux::temperature",
				"linux::battery",
				"linux::cpu",
				"linux::network",
				"linux::disk",
				"linux::adc",
				"serial",
				"gpio::input",
				"w1::thermometer",
				"delay",
				"benetech::gm1356",
			},
			NewPollableSourceFactory(
				s.portmap,
				s.spFactoryMock,
				s.gpioMock,
				s.thermometers,
				WithCPUStatsProvider(&cpuStatsProviderMock{}),
			).ListAvailable(),
		)
	})

	s.Run("with all options", func() {
		r := s.Require()

		r.ElementsMatch(
			[]string{
				"generator::static",
				"generator::random",
				"linux::memory",
				"linux::temperature",
				"linux::battery",
				"linux::cpu",
				"linux::network",
				"linux::disk",
				"linux::adc",
				"serial",
				"gpio::input",
				"w1::thermometer",
				"delay",
				"proxy",
				"thermo::heater",
				"mastech::ms6701",
				"benetech::gm1356",
			},
			NewPollableSourceFactory(
				s.portmap,
				s.spFactoryMock,
				s.gpioMock,
				s.thermometers,
				WithDeviceProxySourceProvider(&deviceProxySourceProviderMock{}),
				WithThermoClient(&thermoSourceClientMock{}),
				WithADCInputProvider(&adcInputProviderMock{}),
				WithCPUStatsProvider(&cpuStatsProviderMock{}),
			).ListAvailable(),
		)
	})
}

func (s *PollableSourceFactoryTestSuite) TestStaticGenerator() {
	sourceM := source.NewMock()

	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[parsed.Unit]{
		{
			Name: "a-ok",

			Kind: "generator::static",
			File: "generator_static.yaml",

			CreatorOn: "NewStaticGenerator",
			CreatorExpArgs: []any{
				dummy.StaticConfig{Channel: "test_ch", Value: 123},
			},
			CreatorReturn: []any{
				sourceM,
				nil,
			},

			ExpRes: sourceM,
		},
		{
			Name: "invalid params",

			Kind: "generator::static",
			File: "empty.yaml",

			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("channel", "validation_required").
				PresentWithCode("value", "validation_required"),
		},
	})
}

func (s *PollableSourceFactoryTestSuite) TestLinuxMemorySensor() {
	sourceM := source.NewMock()

	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[parsed.Unit]{
		{
			Name: "a-ok",

			Kind: "linux::memory",
			File: "empty.yaml",

			CreatorOn:      "NewLinuxMemorySensor",
			CreatorExpArgs: nil,
			CreatorReturn: []any{
				sourceM,
				nil,
			},

			ExpRes: sourceM,
		},
	})
}

func (s *PollableSourceFactoryTestSuite) TestLinuxTemperatureSensor() {
	sourceM := source.NewMock()

	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[parsed.Unit]{
		{
			Name: "a-ok",

			Kind: "linux::temperature",
			File: "linux_temperature.yaml",

			CreatorOn: "NewLinuxTemperatureSensor",
			CreatorExpArgs: []any{
				"/sys/class/hwmon/hwmon1/temp1_input",
			},
			CreatorReturn: []any{
				sourceM,
				nil,
			},

			ExpRes: sourceM,
		},
	})
}

func (s *PollableSourceFactoryTestSuite) TestRandomGenerator() {
	sourceM := source.NewMock()

	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[parsed.Unit]{
		{
			Name: "a-ok",

			Kind: "generator::random",
			File: "generator_random.yaml",

			CreatorOn: "NewRandomGenerator",
			CreatorExpArgs: []any{
				dummy.RandomConfig{Channel: "test_ch", Multiplier: 1},
			},
			CreatorReturn: []any{
				sourceM,
				nil,
			},

			ExpRes: sourceM,
		},
		{
			Name: "invalid params",

			Kind: "generator::static",
			File: "empty.yaml",

			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("channel", "validation_required").
				PresentWithCode("value", "validation_required"),
		},
	})
}

func (s *PollableSourceFactoryTestSuite) TestSerial() {
	sourceM := source.NewMock()

	s.spFactoryMock.
		On("Make", "test::driver", mock.AnythingOfType("yaml.Node")).
		Run(func(args mock.Arguments) {
			var opts testDriverParams

			node := args.Get(1).(yaml.Node)

			err := node.Decode(&opts)
			s.Require().NoError(err)

			s.Require().NoError(opts.Validate())
		}).
		Return(parsed.Ok(
			func(port serial.Serial) (source.PollableSource, error) {
				s.Require().Equal(s.portM, port)
				return sourceM, nil
			},
		), nil).Once()

	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[parsed.Unit]{
		{
			Name: "a-ok",

			Kind:   "serial",
			File:   "serial.yaml",
			ExpRes: sourceM,
		},
		{
			Name: "invalid params",

			Kind: "serial",
			File: "empty.yaml",

			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("port_name", "validation_required").
				PresentWithCode("driver", "validation_required"),
		},
	})
}

func (s *PollableSourceFactoryTestSuite) TestGPIOInputSource() {
	sourceM := source.NewMock()
	s.gpioMock.On("GetInput", "gpio_input1").Return(s.gpioInputM, nil).Once()
	s.gpioMock.On("GetInput", "invalid_input").Return(s.gpioInputM, errors.New("invalid input")).Once()

	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[parsed.Unit]{
		{
			Name: "a-ok",

			Kind: "gpio::input",
			File: "gpio_input_source.yaml",

			CreatorOn: "NewGPIOInputSource",
			CreatorExpArgs: []any{
				s.gpioInputM,
				true,
			},
			CreatorReturn: []any{
				sourceM,
				nil,
			},

			ExpRes: sourceM,
		},
		{
			Name: "invalid input name",

			Kind: "gpio::input",
			File: "gpio_input_invalid_source.yaml",

			ExpError: errContains("invalid input"),
		},
	})
}

func (s *PollableSourceFactoryTestSuite) TestW1ThermomterSensor() {
	sourceM := source.NewMock()

	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[parsed.Unit]{
		{
			Name: "a-ok",

			Kind: "w1::thermometer",
			File: "w1_thermometer.yaml",

			CreatorOn: "NewW1ThermometerSensor",
			CreatorExpArgs: []any{
				"testdata/w1_therm/w1_slave",
			},
			CreatorReturn: []any{
				sourceM,
				nil,
			},

			ExpRes: sourceM,
		},
	})
}

func (s *PollableSourceFactoryTestSuite) TestThermoSource() {
	sourceM := source.NewMock()

	s.Run("without thermo client", func() {
		s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[parsed.Unit]{
			{
				Name: "unknown kind thermo::heater",

				Kind:     "thermo::heater",
				File:     "empty.yaml",
				ExpError: errContains("unknown kind 'thermo::heater'"),
			},
		})
	})

	s.Run("with thermo client", func() {
		s.initFT(false, true, false, false)

		s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[parsed.Unit]{
			{
				Name: "a-ok",

				Kind: "thermo::heater",
				File: "empty.yaml",

				CreatorOn: "NewThermoSource",
				CreatorExpArgs: []any{
					s.thermoSourceClientM,
				},
				CreatorReturn: []any{
					sourceM,
					nil,
				},

				ExpRes: sourceM,
			},
		})
	})
}

func (s *PollableSourceFactoryTestSuite) TestProxy() {
	s.Run("without device proxy source provider", func() {
		s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[parsed.Unit]{
			{
				Name: "no such kind",

				Kind:     "proxy",
				File:     "proxy.yaml",
				ExpError: errContains("unknown kind 'proxy'"),
			},
		})
	})

	s.Run("with device proxy source provider", func() {
		s.initFT(true, true, true, true)

		sourceM := source.NewMock()

		s.dpSourceProviderM.
			On("NewSource", "some_dev").
			Return(source.NewMock(), nil).Once()

		s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[parsed.Unit]{
			{
				Name: "a-ok",

				Kind:   "proxy",
				File:   "proxy.yaml",
				ExpRes: sourceM,
			},
			{
				Name: "invalid params",

				Kind: "proxy",
				File: "empty.yaml",

				ExpError: vtu.ExpectFieldValidationErrors().
					PresentWithCode("device_name", "validation_required"),
			},
		})
	})
}

func (s *PollableSourceFactoryTestSuite) TestLinuxBatterySensor() {
	sourceM := source.NewMock()

	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[parsed.Unit]{
		{
			Name: "a-ok",

			Kind: "linux::battery",
			File: "linux_battery_source.yaml",

			CreatorOn: "NewLinuxBatterySensor",
			CreatorExpArgs: []any{
				"/sys/class/power_supply/axp20x-battery",
			},
			CreatorReturn: []any{
				sourceM,
				nil,
			},

			ExpRes: sourceM,
		},
		{
			Name: "empty config",

			Kind: "linux::battery",
			File: "empty.yaml",

			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("battery_name", "validation_required"),
		},
	})
}

func (s *PollableSourceFactoryTestSuite) TestLinuxCPUStatsSensor() {
	s.Run("without cpu stats provider", func() {
		s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[parsed.Unit]{
			{
				Name: "no such kind",

				Kind:     "linux::cpu",
				File:     "empty.yaml",
				ExpError: errContains("unknown kind 'linux::cpu'"),
			},
		})
	})

	s.Run("with cpu stats provider", func() {
		s.initFT(true, true, true, true)

		sourceM := source.NewMock()

		s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[parsed.Unit]{
			{
				Name: "a-ok",

				Kind: "linux::cpu",
				File: "empty.yaml",

				CreatorOn: "NewLinuxCPUSensor",
				CreatorExpArgs: []any{
					s.cpuStatsProviderM,
				},
				CreatorReturn: []any{
					sourceM,
					nil,
				},

				ExpRes: sourceM,
			},
		})
	})
}

func (s *PollableSourceFactoryTestSuite) TestLinuxDiskSensor() {
	sourceM := source.NewMock()

	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[parsed.Unit]{
		{
			Name: "a-ok",

			Kind: "linux::disk",
			File: "empty.yaml",

			CreatorOn: "NewLinuxDiskSensor",
			CreatorReturn: []any{
				sourceM,
				nil,
			},

			ExpRes: sourceM,
		},
	})
}

func (s *PollableSourceFactoryTestSuite) TestLinuxADCSensor() {
	sourceM := source.NewMock()

	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[parsed.Unit]{
		{
			Name: "a-ok",

			Kind: "linux::adc",
			File: "adc.yaml",

			CreatorOn: "NewLinuxADCSensor",
			CreatorExpArgs: []any{
				"a1-volt",
				1,
			},
			CreatorReturn: []any{
				sourceM,
				nil,
			},

			ExpRes: sourceM,
		},
		{
			Name: "empty config",

			Kind: "linux::adc",
			File: "empty.yaml",

			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("name", "validation_required"),
		},
	})
}

func (s *PollableSourceFactoryTestSuite) TestMastechMS6701Sensor() {
	sourceM := source.NewMock()

	voutM := gpio.NewIOMock()
	a2outM := gpio.NewIOMock()
	a3outM := gpio.NewIOMock()
	a4outM := gpio.NewIOMock()
	adcInputM := &adcInputMock{}

	s.Run("without adc input provider", func() {
		s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[parsed.Unit]{
			{
				Name: "unknown kind mastech::ms6701",

				Kind:     "mastech::ms6701",
				File:     "empty.yaml",
				ExpError: errContains("unknown kind 'mastech::ms6701'"),
			},
		})
	})

	s.Run("with adc input provider", func() {
		s.initFT(false, false, true, false)

		s.gpioMock.
			On("GetOutput", "gpio_v_out").Return(voutM, nil).Once().
			On("GetOutput", "gpio_a2_out").Return(a2outM, nil).Once().
			On("GetOutput", "gpio_a3_out").Return(a3outM, nil).Once().
			On("GetOutput", "gpio_a4_out").Return(a4outM, nil).Once()

		s.adcInputsMock.On("GetInput", "a1-volt", 1).Return(adcInputM, nil).Once()

		s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[parsed.Unit]{
			{
				Name: "a-ok",

				Kind: "mastech::ms6701",
				File: "ms6701_valid.yaml",

				CreatorOn: "NewMS6701Sensor",
				CreatorExpArgs: []any{
					ms6701.Config{
						VoltageInput: adcInputM,
						PowerOutput:  voutM,
						PowerSwitch:  a2outM,
						ModeSwitch:   a3outM,
						RangeSwitch:  a4outM,
					},
				},
				CreatorReturn: []any{
					sourceM,
					nil,
				},

				ExpRes: sourceM,
			},
			{
				Name: "empty config",

				Kind: "mastech::ms6701",
				File: "empty.yaml",

				ExpError: vtu.ExpectFieldValidationErrors().
					PresentWithCode("adc_input", "validation_required").
					PresentWithCode("power_output", "validation_required").
					PresentWithCode("power_button_output", "validation_required").
					PresentWithCode("mode_button_output", "validation_required").
					PresentWithCode("range_button_output", "validation_required"),
			},
		})
	})
}

func (s *PollableSourceFactoryTestSuite) TestLinuxNetworkSensor() {
	sourceM := source.NewMock()

	s.ft.TestCases(s.T(), []ctu.FactoryTesterCase[parsed.Unit]{
		{
			Name: "a-ok",

			Kind: "linux::network",
			File: "linux_network.yaml",

			CreatorOn: "NewLinuxNetworkSensor",
			CreatorExpArgs: []any{
				"usb0",
			},
			CreatorReturn: []any{
				sourceM,
				nil,
			},

			ExpRes: sourceM,
		},
		{
			Name: "invalid params",

			Kind: "linux::network",
			File: "empty.yaml",

			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("interface", "validation_required"),
		},
	})
}

func TestPollableSourceFactoryTestSuite(t *testing.T) {
	suite.Run(t, &PollableSourceFactoryTestSuite{})
}

type PollableSourceFactoryTestSuite struct {
	suite.Suite

	ft *ctu.FactoryTester[parsed.Unit, source.PollableSource, *pollableSourceCreatorMock]

	portM         *serial.Mock
	spFactoryMock *serialSourceFactoryMock
	portmap       map[string]serial.Serial

	gpioInputM          *gpio.IOMock
	gpioMock            *gpioMock
	adcInputsMock       *adcInputProviderMock
	thermoSourceClientM *thermoSourceClientMock
	cpuStatsProviderM   *cpuStatsProviderMock
	thermometers        []string

	dpSourceProviderM *deviceProxySourceProviderMock
}

func (s *PollableSourceFactoryTestSuite) SetupTest() {
	s.portM = serial.NewMock()
	s.portmap = map[string]serial.Serial{
		"ttyTEST": s.portM,
	}

	s.gpioInputM = gpio.NewIOMock()
	s.gpioMock = &gpioMock{}
	s.thermoSourceClientM = &thermoSourceClientMock{}
	s.adcInputsMock = &adcInputProviderMock{}
	s.cpuStatsProviderM = &cpuStatsProviderMock{}

	s.thermometers = []string{
		"testdata/w1_therm/w1_slave",
	}

	s.spFactoryMock = &serialSourceFactoryMock{}
	s.dpSourceProviderM = &deviceProxySourceProviderMock{}
	s.initFT(false, false, false, false)
}

func (s *PollableSourceFactoryTestSuite) TearDownTest() {
	s.dpSourceProviderM.AssertExpectations(s.T())
	s.spFactoryMock.AssertExpectations(s.T())
	s.gpioMock.AssertExpectations(s.T())
	s.thermoSourceClientM.AssertExpectations(s.T())
	s.adcInputsMock.AssertExpectations(s.T())
	s.cpuStatsProviderM.AssertExpectations(s.T())
}

func (s *PollableSourceFactoryTestSuite) initFT(deviceProxyEnabled bool, thermoClientEnabled bool, adcInputsEnabled bool, cpuStatsProviderEnabled bool) {
	s.ft = &ctu.FactoryTester[parsed.Unit, source.PollableSource, *pollableSourceCreatorMock]{
		TestDataPath: "testdata",

		MkFactory: func(pc *pollableSourceCreatorMock) cfact.Factory[parsed.Unit, source.PollableSource] {
			return newPollableSourceFactoryWithSourceCreator(
				map[string]serial.Serial{
					"ttyTEST": s.portM,
				},
				s.spFactoryMock,
				s.gpioMock,
				s.thermometers,
				pc,
				g.UseSome(
					g.Use(
						WithDeviceProxySourceProvider(s.dpSourceProviderM),
					).If(deviceProxyEnabled),
					g.Use(
						WithThermoClient(s.thermoSourceClientM),
					).If(thermoClientEnabled),
					g.Use(
						WithADCInputProvider(s.adcInputsMock),
					).If(adcInputsEnabled),
					g.Use(
						WithCPUStatsProvider(s.cpuStatsProviderM),
					).If(cpuStatsProviderEnabled),
				)...,
			)
		},

		MkCreatorMock: func() *pollableSourceCreatorMock {
			return &pollableSourceCreatorMock{}
		},
	}
}

type pollableSourceCreatorMock struct {
	mock.Mock
}

var _ pollableSourceCreator = (*pollableSourceCreatorMock)(nil)

func (m *pollableSourceCreatorMock) NewDummyStaticGenerator(params dummy.StaticConfig) (source.PollableSource, error) {
	args := m.Called(params)
	return args.Get(0).(source.PollableSource), args.Error(1)
}

func (m *pollableSourceCreatorMock) NewStaticGenerator(params dummy.StaticConfig) (source.PollableSource, error) {
	args := m.Called(params)
	return args.Get(0).(source.PollableSource), args.Error(1)
}

func (m *pollableSourceCreatorMock) NewRandomGenerator(params dummy.RandomConfig) (source.PollableSource, error) {
	args := m.Called(params)
	return args.Get(0).(source.PollableSource), args.Error(1)
}

func (m *pollableSourceCreatorMock) NewLinuxCPUSensor(provider cpu.StatsProvider) (source.PollableSource, error) {
	args := m.Called(provider)
	return args.Get(0).(source.PollableSource), args.Error(1)
}

func (m *pollableSourceCreatorMock) NewLinuxDiskSensor() (source.PollableSource, error) {
	args := m.Called()
	return args.Get(0).(source.PollableSource), args.Error(1)
}

func (m *pollableSourceCreatorMock) NewLinuxMemorySensor() (source.PollableSource, error) {
	args := m.Called()
	return args.Get(0).(source.PollableSource), args.Error(1)
}

func (m *pollableSourceCreatorMock) NewLinuxTemperatureSensor(src string) (source.PollableSource, error) {
	args := m.Called(src)
	return args.Get(0).(source.PollableSource), args.Error(1)
}

func (m *pollableSourceCreatorMock) NewLinuxNetworkSensor(iface string) (source.PollableSource, error) {
	args := m.Called(iface)
	return args.Get(0).(source.PollableSource), args.Error(1)
}

func (m *pollableSourceCreatorMock) NewWirenboardADCSensor() (source.PollableSource, error) {
	args := m.Called()
	return args.Get(0).(source.PollableSource), args.Error(1)
}

func (m *pollableSourceCreatorMock) NewWirenboardPCBTemperatureSensor() (source.PollableSource, error) {
	args := m.Called()
	return args.Get(0).(source.PollableSource), args.Error(1)
}

func (m *pollableSourceCreatorMock) NewDeviceProxySensor(deviceName string) (source.PollableSource, error) {
	args := m.Called(deviceName)
	return args.Get(0).(source.PollableSource), args.Error(1)
}

func (m *pollableSourceCreatorMock) NewGPIOInputSource(input gpio.Input, inverted bool) (source.PollableSource, error) {
	args := m.Called(input, inverted)
	return args.Get(0).(source.PollableSource), args.Error(1)
}

func (m *pollableSourceCreatorMock) NewLinuxBatterySensor(src string) (source.PollableSource, error) {
	args := m.Called(src)
	return args.Get(0).(source.PollableSource), args.Error(1)
}

func (m *pollableSourceCreatorMock) NewW1ThermometerSensor(src string) (source.PollableSource, error) {
	args := m.Called(src)
	return args.Get(0).(source.PollableSource), args.Error(1)
}

func (m *pollableSourceCreatorMock) NewThermoSource(client thermoSource.Client) (source.PollableSource, error) {
	args := m.Called(client)
	return args.Get(0).(source.PollableSource), args.Error(1)
}

func (m *pollableSourceCreatorMock) NewMS6701Sensor(cfg ms6701.Config) (source.PollableSource, error) {
	args := m.Called(cfg)
	return args.Get(0).(source.PollableSource), args.Error(1)
}

func (m *pollableSourceCreatorMock) NewLinuxADCSensor(name string, channel int) (source.PollableSource, error) {
	args := m.Called(name, channel)
	return args.Get(0).(source.PollableSource), args.Error(1)
}

type serialSourceFactoryMock struct {
	mock.Mock
}

var _ cfact.Factory[serial.Serial, source.PollableSource] = (*serialSourceFactoryMock)(nil)

func (m *serialSourceFactoryMock) ListAvailable() []string {
	args := m.Called()
	return args.Get(0).([]string)
}

func (m *serialSourceFactoryMock) Make(kind string, node yaml.Node) parsed.Value[serial.Serial, source.PollableSource] {
	args := m.Called(kind, node)
	return args.Get(0).(parsed.Value[serial.Serial, source.PollableSource])
}

type testDriverParams struct {
	TestOption string `yaml:"test_option" json:"test_option"`
}

func (p testDriverParams) Validate() error {
	return validation.ValidateStruct(
		&p,
		validation.Field(&p.TestOption, validation.Required),
	)
}

type deviceProxySourceProviderMock struct {
	mock.Mock
}

func (m *deviceProxySourceProviderMock) NewSource(deviceName string) (source.PollableSource, error) {
	args := m.Called(deviceName)
	return args.Get(0).(source.PollableSource), args.Error(1)
}

type gpioMock struct {
	mock.Mock
}

type thermoSourceClientMock struct {
	mock.Mock
}

func (m *thermoSourceClientMock) IsHeaterEnabled(context.Context) (bool, error) {
	args := m.Called()
	return args.Bool(0), args.Error(1)
}

func (m *gpioMock) GetInput(name string) (gpio.Input, error) {
	args := m.Called(name)
	return args.Get(0).(gpio.Input), args.Error(1)
}

func (m *gpioMock) GetOutput(name string) (gpio.Output, error) {
	args := m.Called(name)
	return args.Get(0).(gpio.Output), args.Error(1)
}

type adcInputProviderMock struct {
	mock.Mock
}

func (m *adcInputProviderMock) GetInput(name string, channel int) (ps.ADCInput, error) {
	args := m.Called(name, channel)
	return args.Get(0).(ps.ADCInput), args.Error(1)
}

type adcInputMock struct {
	mock.Mock
}

func (m *adcInputMock) Value() (float64, error) {
	args := m.Called()
	return args.Get(0).(float64), args.Error(1)
}

type cpuStatsProviderMock struct {
	mock.Mock
}

func (m *cpuStatsProviderMock) CPUCount(logical bool) (int, error) {
	args := m.Called(logical)
	return args.Int(0), args.Error(1)
}

func (m *cpuStatsProviderMock) CPUPercentWithContext(_ context.Context, interval time.Duration, percpu bool) ([]float64, error) {
	args := m.Called(interval, percpu)
	return args.Get(0).([]float64), args.Error(1)
}

func (m *cpuStatsProviderMock) LoadAvgWithContext(_ context.Context) (*load.AvgStat, error) {
	args := m.Called()
	return args.Get(0).(*load.AvgStat), args.Error(1)
}

func (m *cpuStatsProviderMock) UptimeWithContext(_ context.Context) (uint64, error) {
	args := m.Called()
	return args.Get(0).(uint64), args.Error(1)
}

type errContains string

func (m errContains) Match(t vtu.TestingT, err error) {
	require.ErrorContains(t, err, string(m))
}
