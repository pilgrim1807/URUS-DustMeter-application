package parser

import (
	"fmt"
	"testing"

	vtu "urus.city/projects/hardware/common/go/validationx/test_utils"
	"urus.city/projects/hardware/common/adapters/serial"
)

func TestValidation(t *testing.T) {
	tcs := []vtu.TestCase{
		{
			Name: "empty config",
			In:   PortConfig{},
			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("name", "validation_required").
				PresentWithCode("device", "validation_required").
				PresentWithCode("baud_rate", "validation_required").
				PresentWithCode("data_bits", "validation_required").
				PresentWithCode("stop_bits", "validation_required").
				PresentWithCode("parity_mode", "validation_required"),
		},
	}

	for _, baudRate := range []serial.BaudRate{
		serial.BaudRate50,
		serial.BaudRate75,
		serial.BaudRate110,
		serial.BaudRate134,
		serial.BaudRate150,
		serial.BaudRate200,
		serial.BaudRate300,
		serial.BaudRate600,
		serial.BaudRate1200,
		serial.BaudRate1800,
		serial.BaudRate2400,
		serial.BaudRate4800,
		serial.BaudRate7200,
		serial.BaudRate9600,
		serial.BaudRate14400,
		serial.BaudRate19200,
		serial.BaudRate28800,
		serial.BaudRate38400,
		serial.BaudRate57600,
		serial.BaudRate76800,
		serial.BaudRate115200,
		serial.BaudRate230400,
	} {
		for _, dataBits := range []serial.DataBits{serial.DataBits8} {
			for _, stopBits := range []serial.StopBits{serial.StopBits1} {
				for _, parityMode := range []serial.ParityMode{
					serial.ParityModeNone,
					serial.ParityModeEven,
					serial.ParityModeOdd,
				} {

					tcs = append(tcs, vtu.TestCase{
						Name: fmt.Sprintf("valid config(br=%v; db=%v; sb=%v; pm=%v)", baudRate, dataBits, stopBits, parityMode),
						In: PortConfig{
							Name:       "ttyS0",
							Device:     "/dev/ttyS0",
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

	vtu.RunValidationTests(t, tcs)
}
