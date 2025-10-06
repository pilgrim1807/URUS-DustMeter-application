package validationx

import (
	"fmt"
	"testing"

	validation "github.com/go-ozzo/ozzo-validation/v4"

	th "urus.city/common/go/types/time_helpers"
)

func TestOpenness(t *testing.T) {
	permCases := []validCase{}

	forAllBoolPerm4 := func(fn func(bool, bool, bool, bool)) {
		bools := []bool{true, false}
		for _, actualLeft := range bools {
			for _, actualRight := range bools {
				for _, expLeft := range bools {
					for _, expRight := range bools {
						fn(actualLeft, actualRight, expLeft, expRight)
					}
				}
			}
		}
	}

	forAllBoolPerm4(func(actualLeft, actualRight, expLeft, expRight bool) {
		permCases = append(
			permCases,
			validCase{
				name: fmt.Sprintf("exp : (%v,%v), actual : (%v,%v)", expLeft, expRight, actualLeft, actualRight),

				in:   th.TimeInterval{IsLeftOpen: actualLeft, IsRightOpen: actualRight},
				rule: Openness(expLeft, expRight),

				expValid: actualLeft == expLeft && actualRight == expRight,
			},
		)
	})

	otherCases := []validCase{
		{
			name: "non-interval type",

			in:   123,
			rule: Openness(true, false),

			expInternalErr: "can't validate interval openness of an object of type int",
		},
		{
			name: "typed nil",

			in:   (*th.TimeInterval)(nil),
			rule: Openness(true, false),

			expInternalErr: "can't validate interval openness of a nil",
		},
		{
			name: "untyped nil",

			in:   nil,
			rule: Openness(true, false),

			expInternalErr: "can't validate interval openness of a nil",
		},
	}

	cases := append(permCases, otherCases...)

	setErrFn := func(r interface{}, err validation.Error) validation.Rule {
		return r.(OpennessRule).ErrorObject(err)
	}

	testValidCases(t, cases, ErrOpennessInvalid, setErrFn)
}
