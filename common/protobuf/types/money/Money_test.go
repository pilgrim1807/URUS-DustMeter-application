package money

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	type testCase struct {
		name       string
		inAmount   decimal.Decimal
		inCurrency Currency
		expOut     string
		expError   error
	}

	tcs := []testCase{
		{
			name:       "24 EUR",
			inAmount:   mustDecimalFromString("24"),
			inCurrency: CurrencyEUR,
			expOut:     "24 EUR",
		},
		{
			name:       "13.99 USD",
			inAmount:   mustDecimalFromString("13.99"),
			inCurrency: CurrencyUSD,
			expOut:     "13.99 USD",
		},
		{
			name:       "11.99 RUB",
			inAmount:   mustDecimalFromString("11.99"),
			inCurrency: CurrencyRUB,
			expOut:     "11.99 RUB",
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			c, err := New(tc.inAmount, tc.inCurrency)
			if tc.expError != nil {
				r.Error(err)
				r.Equal(tc.expError.Error(), err.Error())
			} else {
				r.NoError(err)
				r.Equal(tc.expOut, c.String())
			}
		})
	}
}

func TestNewFromString(t *testing.T) {
	type testCase struct {
		name     string
		in       string
		expOut   string
		expError error
	}

	tcs := []testCase{
		{
			name:   "valid 10 USD",
			in:     "10 USD",
			expOut: "10 USD",
		},
		{
			name:   "valid 12.99 USD",
			in:     "12.99 USD",
			expOut: "12.99 USD",
		},
		{
			name:     "invalid 13,23 USD",
			in:       "13,23 USD",
			expError: errors.New("can't convert 13,23 to decimal"),
		},
		{
			name:     "invalid value: currency only: USD",
			in:       "USD",
			expError: errors.New("malformed string: USD"),
		},
		{
			name:     "invalid value: nothing like a money stuff",
			in:       "some stuff",
			expError: errors.New("can't convert some to decimal: exponent is not numeric"),
		},
		{
			name:     "invalid value: without currency code",
			in:       "10",
			expError: errors.New("malformed string: 10"),
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			c, err := FromString(tc.in)
			if tc.expError != nil {
				r.Error(err)
				r.Equal(tc.expError.Error(), err.Error())
			} else {
				r.NoError(err)
				r.Equal(tc.expOut, c.String())
			}
		})
	}
}

func TestMoneyString(t *testing.T) {
	r := require.New(t)

	m := &Money{
		amount: mustDecimalFromString("123.34"),
		code:   "USD",
	}

	r.Equal("123.34 USD", m.String())
}

func TestMoneyProto(t *testing.T) {
	r := require.New(t)

	m, err := FromString("12.99 USD")
	r.NoError(err)

	pbm, err := m.Proto()
	r.NoError(err)

	rm, err := FromProto(pbm)
	r.NoError(err)

	r.Equal("12.99 USD", rm.String())
}

func TestMoneyJSON(t *testing.T) {
	r := require.New(t)

	m, err := FromString("12.99 RUB")
	r.NoError(err)

	v, err := json.Marshal(m)
	r.NoError(err)

	r.JSONEq(`"12.99 RUB"`, string(v))

	rm := &Money{}
	err = json.Unmarshal(v, rm)
	r.NoError(err)

	r.Equal("12.99 RUB", rm.String())
}

func TestAmountCurrency(t *testing.T) {
	r := require.New(t)

	m, err := FromString("125.99 USD")
	r.NoError(err)
	r.Equal("125.99", m.Amount().String())
	r.Equal("USD", m.Currency().String())
}

func mustDecimalFromString(s string) decimal.Decimal {
	d, err := decimal.NewFromString(s)
	if err != nil {
		panic(err)
	}
	return d
}
