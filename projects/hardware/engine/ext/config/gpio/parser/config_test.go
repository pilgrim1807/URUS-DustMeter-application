package parser

import (
	"testing"

	vtu "urus.city/projects/hardware/common/go/validationx/test_utils"
)

func TestValidation(t *testing.T) {
	vtu.RunValidationTests(t, []vtu.TestCase{
		{
			Name: "valid input config",
			In: &GPIOConfig{
				Name:   "pin1",
				Chip:   0,
				Offset: 10,
				Mode:   "input",
			},
		},
		{
			Name: "valid output config",
			In: &GPIOConfig{
				Name:   "pin1",
				Chip:   1,
				Offset: 10,
				Mode:   "output",
			},
		},
		{
			Name: "invalid `as` value",
			In: &GPIOConfig{
				Name:   "pin1",
				Chip:   1,
				Offset: 10,
				Mode:   "invalid",
			},
			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("mode", "validation_in_invalid"),
		},
		{
			Name: "empty config",
			In:   &GPIOConfig{},
			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("name", "validation_required").
				PresentWithCode("mode", "validation_required"),
		},
	})
}
