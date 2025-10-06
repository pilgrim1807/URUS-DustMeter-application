package serial

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	vtu "urus.city/projects/hardware/common/go/validationx/test_utils"

)

func TestConfigValidation(t *testing.T) {
	type testCase struct {
		name     string
		in       Config
		expError vtu.ErrorMatcher
	}

	tcs := []testCase{
		{
			name: "empty config",
			in:   Config{},
			expError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("baud_rate", "validation_required").
				PresentWithCode("data_bits", "validation_required").
				PresentWithCode("stop_bits", "validation_required").
				PresentWithCode("parity_mode", "validation_required").
				PresentWithCode("port_name", "validation_required"),
		},
	}

	for _, baudRate := range []BaudRate{
		BaudRate50,
		BaudRate75,
		BaudRate110,
		BaudRate134,
		BaudRate150,
		BaudRate200,
		BaudRate300,
		BaudRate600,
		BaudRate1200,
		BaudRate1800,
		BaudRate2400,
		BaudRate4800,
		BaudRate7200,
		BaudRate9600,
		BaudRate14400,
		BaudRate19200,
		BaudRate28800,
		BaudRate38400,
		BaudRate57600,
		BaudRate76800,
		BaudRate115200,
		BaudRate230400,
	} {
		for _, dataBits := range []DataBits{DataBits8} {
			for _, stopBits := range []StopBits{StopBits1} {
				for _, parityMode := range []ParityMode{
					ParityModeNone,
					ParityModeEven,
					ParityModeOdd,
				} {

					tcs = append(tcs, testCase{
						name: fmt.Sprintf("valid config(br=%v; db=%v; sb=%v; pm=%v)", baudRate, dataBits, stopBits, parityMode),
						in: Config{
							PortName:   "/dev/ttyUSB0",
							BaudRate:   baudRate,
							DataBits:   dataBits,
							StopBits:   stopBits,
							ParityMode: parityMode,
						},
					})

				}
			}
		}
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			err := tc.in.Validate()
			if tc.expError == nil {
				r.NoError(err)
			} else {
				r.Error(err)
				tc.expError.Match(t, err)
			}
		})
	}
}
