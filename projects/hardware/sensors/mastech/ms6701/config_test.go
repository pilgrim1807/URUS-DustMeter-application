package ms6701

import (
	"testing"

	vtu "urus.city/projects/hardware/common/go/validationx/test_utils"
	"urus.city/projects/hardware/wirenboard/gpio"
)

func TestConfig(t *testing.T) {
	vtu.RunValidationTests(t, []vtu.TestCase{
		{
			Name: "a-ok",
			In: &Config{
				VoltageInput: &inputMock{},
				PowerOutput:  gpio.NewIOMock(),
				PowerSwitch:  gpio.NewIOMock(),
				ModeSwitch:   gpio.NewIOMock(),
				RangeSwitch:  gpio.NewIOMock(),
			},
		},
		{
			Name: "empty config",
			In:   &Config{},
			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("VoltageInput", "validation_required").
				PresentWithCode("PowerOutput", "validation_required").
				PresentWithCode("PowerSwitch", "validation_required").
				PresentWithCode("ModeSwitch", "validation_required").
				PresentWithCode("RangeSwitch", "validation_required"),
		},
	})
}
