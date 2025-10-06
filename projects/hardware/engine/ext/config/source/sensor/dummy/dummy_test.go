package dummy

import (
	"testing"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/stretchr/testify/require"
	vtu "urus.city/projects/hardware/common/go/validationx/test_utils"
)

func TestRandomParamsValidation(t *testing.T) {
	tcs := []vtu.TestCase{
		{
			Name: "empty config",
			In:   &RandomConfig{},
			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("channel", "validation_required").
				PresentWithCode("multiplier", "validation_required"),
		},
		{
			Name: "valid config",
			In: RandomConfig{
				Channel:    "dummy_channel",
				Multiplier: 2,
			},
		},
	}

	vtu.RunValidationTests(t, tcs)
}

func TestStaticParamsValidation(t *testing.T) {
	tcs := []vtu.TestCase{
		{
			Name: "empty config",
			In:   &StaticConfig{},
			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("channel", "validation_required").
				PresentWithCode("value", "validation_required"),
		},
		{
			Name: "valid config",
			In: &StaticConfig{
				Channel: "dummy_channel",
				Value:   123,
			},
		},
	}

	vtu.RunValidationTests(t, tcs)
}

func TestNewStaticGenerator(t *testing.T) {
	r := require.New(t)

	out, err := NewStaticGenerator(StaticConfig{
		Channel: "dummy",
		Value:   123,
	})
	r.NoError(err)
	r.NotNil(out)

	_, err = NewStaticGenerator(StaticConfig{})
	r.ErrorAs(err, &validation.Errors{})
}

func TestNewRandomGenerator(t *testing.T) {
	r := require.New(t)

	out, err := NewRandomGenerator(RandomConfig{
		Channel:    "dummy",
		Multiplier: 123,
	})
	r.NoError(err)
	r.NotNil(out)

	_, err = NewRandomGenerator(RandomConfig{})
	r.ErrorAs(err, &validation.Errors{})
}
