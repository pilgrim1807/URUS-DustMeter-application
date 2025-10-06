package validationx

import (
	"fmt"
	"testing"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

func TestStringIn(t *testing.T) {
	allowed := []string{"xxx", "abc"}

	expErr := validation.NewError(
		validation.ErrInInvalid.Code(),
		fmt.Sprintf("is not among the allowed values: %v", allowed),
	)

	tcs := []validCase{
		{
			name:     "case sensitive: ok",
			in:       "abc",
			rule:     StringIn(true, allowed...),
			expValid: true,
		},
		{
			name:     "case sensitive: fail",
			in:       "abC",
			rule:     StringIn(true, allowed...),
			expValid: false,
		},
		{
			name:     "case insensitive: ok",
			in:       "abC",
			rule:     StringIn(false, allowed...),
			expValid: true,
		},
		{
			name:     "case insensitive: fail",
			in:       "abCx",
			rule:     StringIn(false, allowed...),
			expValid: false,
		},
	}

	setErrFn := func(r interface{}, err validation.Error) validation.Rule {
		return r.(validation.StringRule).ErrorObject(err)
	}

	testValidCases(t, tcs, expErr, setErrFn)
}
