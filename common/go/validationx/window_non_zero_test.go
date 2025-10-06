package validationx

import (
	"testing"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"

	th "urus.city/common/go/types/time_helpers"
)

func TestNonZeroWindow(t *testing.T) {
	cases := []validCase{
		{
			name: "non zero window",

			in:   th.WindowOfSize(1 * time.Second),
			rule: NonZeroWindow(),

			expValid: true,
		},
		{
			name: "zero window",

			in:   th.WindowOfSize(0),
			rule: NonZeroWindow(),

			expValid: false,
		},
	}

	setErrFn := func(r interface{}, err validation.Error) validation.Rule {
		return r.(NonZeroWindowRule).ErrorObject(err)
	}

	testValidCases(t, cases, ErrZeroWindow, setErrFn)
}
