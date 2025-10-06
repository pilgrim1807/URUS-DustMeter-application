package dustmon

import (
	"testing"

	vtu "urus.city/projects/hardware/common/go/validationx/test_utils"
	"urus.city/projects/hardware/common/adapters/serial"
)

func TestValidateConfig(t *testing.T) {
	vtu.RunValidationTests(t, []vtu.TestCase{
		{
			Name: "empty mode",
			In: &Config{
				Port: serial.NewMock(),
			},
		},
		{
			Name: "mode default",
			In: &Config{
				Port: serial.NewMock(),
				Mode: "default",
			},
		},
		{
			Name: "mode exteded",
			In: &Config{
				Port: serial.NewMock(),
				Mode: "extended",
			},
		},
		{
			Name: "mode invalid",
			In: &Config{
				Port: serial.NewMock(),
				Mode: "invalid",
			},
			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("Mode", "validation_in_invalid"),
		},
		{
			Name: "empty config",
			In:   &Config{},
			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("Port", "validation_required"),
		},
	})
}
