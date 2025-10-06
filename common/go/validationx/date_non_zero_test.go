package validationx

import (
	"testing"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"urus.city/common/go/types/civil"
)

func TestNonZeroDate(t *testing.T) {
	cases := []validCase{
		{
			name: "non zero date",

			in:   civil.DateOf(time.Now()),
			rule: NonZeroDate(),

			expValid: true,
		},
		{
			name: "zero date",

			in:   civil.Date{},
			rule: NonZeroDate(),

			expValid: false,
		},
	}

	setErrFn := func(r interface{}, err validation.Error) validation.Rule {
		return r.(NonZeroDateRule).ErrorObject(err)
	}

	testValidCases(t, cases, ErrZeroDate, setErrFn)
}
