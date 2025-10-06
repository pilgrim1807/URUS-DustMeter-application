package money

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/pkg/errors"
	"github.com/shopspring/decimal"

	pb "urus.city/common/protobuf/types"
)

var (
	_ json.Marshaler   = (*Money)(nil)
	_ json.Unmarshaler = (*Money)(nil)
	_ fmt.Stringer     = (*Money)(nil)
)

// Currency ...
type Currency string

const (
	// CurrencyUNKNOWN ...
	CurrencyUNKNOWN Currency = "UNKNOWN"

	// CurrencyRUB ...
	CurrencyRUB Currency = "RUB"

	// CurrencyUSD ...
	CurrencyUSD Currency = "USD"

	// CurrencyEUR ...
	CurrencyEUR Currency = "EUR"
)

func (c Currency) String() string {
	return string(c)
}

// Money type
type Money struct {
	code   Currency
	amount decimal.Decimal
}

// New creates new Money type
func New(v decimal.Decimal, c Currency) (*Money, error) {
	m := &Money{
		code:   c,
		amount: v,
	}
	return m, nil
}

// FromProto creates new Money from protobuf model
func FromProto(in *pb.Money) (*Money, error) {
	units := decimal.NewFromInt(in.GetUnits())
	nanos := decimal.NewFromInt32(in.GetNanos()).Div(decimal.NewFromInt32(1e9))

	amount := units.Add(nanos)

	cc, err := UnmapCurrency(in.GetCurrencyCode())
	if err != nil {
		return nil, err
	}

	return New(amount, cc)
}

// FromString creates new Money type from string
func FromString(in string) (*Money, error) {
	pair := strings.SplitN(in, " ", 2)
	if len(pair) != 2 {
		return nil, errors.Errorf("malformed string: %s", in)
	}

	v, err := decimal.NewFromString(pair[0])
	if err != nil {
		return nil, err
	}

	c, err := NewCurrencyFromString(pair[1])
	if err != nil {
		return nil, err
	}

	return New(v, c)
}

// Amount ...
func (m *Money) Amount() decimal.Decimal {
	return m.amount
}

// Currency ...
func (m *Money) Currency() Currency {
	return m.code
}

// CurrencyCode returns the currency code
func (m *Money) CurrencyCode() string {
	return string(m.code)
}

// String serves to stringify Money object
func (m *Money) String() string {
	return fmt.Sprintf("%s %s", m.amount.String(), m.code)
}

// Proto ...
func (m *Money) Proto() (*pb.Money, error) {
	cc, err := MapCurrency(m.code)
	if err != nil {
		return nil, err
	}

	v := m.amount.Mul(decimal.New(1e9, 0)).IntPart()

	return &pb.Money{
		Units:        v / 1e9,
		Nanos:        int32(v - v/1e9*1e9),
		CurrencyCode: cc,
	}, nil
}

// MarshalJSON ...
func (m *Money) MarshalJSON() ([]byte, error) {
	return []byte(strconv.Quote(m.String())), nil
}

// UnmarshalJSON ...
func (m *Money) UnmarshalJSON(in []byte) error {
	v, err := strconv.Unquote(string(in))
	if err != nil {
		return err
	}

	newm, err := FromString(v)
	if err != nil {
		return err
	}

	m.amount = newm.amount
	m.code = newm.code

	return nil
}

// NewCurrencyFromString ...
func NewCurrencyFromString(s string) (Currency, error) {
	switch s {
	case "RUB":
		return CurrencyRUB, nil
	case "USD":
		return CurrencyUSD, nil
	case "EUR":
		return CurrencyEUR, nil
	}
	return CurrencyUNKNOWN, errors.Errorf("unknown currency %s", s)
}

// UnmapCurrency ...
func UnmapCurrency(in pb.Currency) (Currency, error) {
	switch in {
	case pb.Currency_RUB:
		return CurrencyRUB, nil
	case pb.Currency_USD:
		return CurrencyUSD, nil
	case pb.Currency_EUR:
		return CurrencyEUR, nil
	}

	return CurrencyUNKNOWN, errors.Errorf("unknown currency %v", in)
}

// MapCurrency ...
func MapCurrency(in Currency) (pb.Currency, error) {
	switch in {
	case CurrencyRUB:
		return pb.Currency_RUB, nil
	case CurrencyUSD:
		return pb.Currency_USD, nil
	case CurrencyEUR:
		return pb.Currency_EUR, nil
	}
	return pb.Currency_UNKNOWN, errors.Errorf("unknown currency %s", in)
}
