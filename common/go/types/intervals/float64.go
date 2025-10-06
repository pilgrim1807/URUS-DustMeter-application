package intervals

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strconv"

	"github.com/pkg/errors"
)

var (
	_ fmt.Stringer     = (*Float64Interval)(nil)
	_ sql.Scanner      = (*Float64Interval)(nil)
	_ json.Marshaler   = (*Float64Interval)(nil)
	_ json.Unmarshaler = (*Float64Interval)(nil)

	_ driver.Valuer = Float64Interval{}

	numRangeRegex = regexp.MustCompile(`^([\[\(])([^,]+),([^\)]+)([\]\)])$`)
)

// Float64Interval ...
type Float64Interval struct {
	Start       float64 `json:"start"`
	End         float64 `json:"end"`
	IsLeftOpen  bool    `json:"is_left_open"`
	IsRightOpen bool    `json:"is_right_open"`
}

// NewClosedFloat64Interval ...
func NewClosedFloat64Interval(start, end float64) Float64Interval {
	return Float64Interval{
		Start:       start,
		End:         end,
		IsLeftOpen:  false,
		IsRightOpen: false,
	}
}

// NewInfiniteFloat64Interval ...
func NewInfiniteFloat64Interval() Float64Interval {
	return Float64Interval{
		Start:       math.Inf(-1),
		End:         math.Inf(1),
		IsLeftOpen:  true,
		IsRightOpen: true,
	}
}

// NewEmptyFloat64Interval ...
func NewEmptyFloat64Interval() Float64Interval {
	return Float64Interval{
		Start:       0,
		End:         0,
		IsLeftOpen:  true,
		IsRightOpen: true,
	}
}

type pidx struct {
	loc  string
	open bool
}

var parens = map[pidx]string{
	{"left", false}:  "[",
	{"left", true}:   "(",
	{"right", false}: "]",
	{"right", true}:  ")",
}

func (fi Float64Interval) String() string {
	return fmt.Sprintf(
		"Float64Interval: %s%v, %v%s",
		parens[pidx{"left", fi.IsLeftOpen}],
		fi.Start,
		fi.End,
		parens[pidx{"right", fi.IsRightOpen}],
	)
}

// Includes checks where x is included in the interval
func (fi Float64Interval) Includes(x float64) bool {
	switch {
	case fi.IsLeftOpen && fi.IsRightOpen:
		return (x > fi.Start) && (x < fi.End)
	case fi.IsLeftOpen && !fi.IsRightOpen:
		return (x > fi.Start) && (x <= fi.End)
	case !fi.IsLeftOpen && fi.IsRightOpen:
		return (x >= fi.Start) && (x < fi.End)
	case !fi.IsLeftOpen && !fi.IsRightOpen:
		return (x >= fi.Start) && (x <= fi.End)
	}

	return false
}

// IsEmpty ...
func (fi Float64Interval) IsEmpty() bool {
	return fi.Start == fi.End && (fi.IsRightOpen || fi.IsLeftOpen)
}

// Parse parses float interval string
func (fi *Float64Interval) Parse(t string) error {
	if t == "empty" {
		*fi = NewEmptyFloat64Interval()
		return nil
	}

	rs := numRangeRegex.FindStringSubmatch(t)

	if len(rs) != 5 {
		return fmt.Errorf("input string has a wrong shape: %v", t)
	}

	openBrackS := rs[1]
	startS := rs[2]
	endS := rs[3]
	closeBrackS := rs[4]

	start, err := strconv.ParseFloat(startS, 64)
	if err != nil {
		return errors.Wrap(err, "failed to parse start value")
	}

	end, err := strconv.ParseFloat(endS, 64)
	if err != nil {
		return errors.Wrap(err, "failed to parse end value")
	}

	*fi = Float64Interval{
		Start:       start,
		End:         end,
		IsLeftOpen:  openBrackS == "(",
		IsRightOpen: closeBrackS == ")",
	}

	return nil
}

// Serialize provides string representation of float interval
func (fi Float64Interval) Serialize() string {
	if fi.IsEmpty() {
		return "empty"
	}

	return parens[pidx{"left", fi.IsLeftOpen}] +
		strconv.FormatFloat(fi.Start, 'f', -1, 64) +
		"," +
		strconv.FormatFloat(fi.End, 'f', -1, 64) +
		parens[pidx{"right", fi.IsRightOpen}]
}

// Scan implements sql.Scanner interface
func (fi *Float64Interval) Scan(src interface{}) error {
	in := string(src.([]byte))
	return fi.Parse(in)
}

// Value method implements driver.Valuer interface
func (fi Float64Interval) Value() (driver.Value, error) {
	return fi.Serialize(), nil
}

// MarshalJSON implements json.Marshaler
func (fi Float64Interval) MarshalJSON() ([]byte, error) {
	type Alias Float64Interval
	return json.Marshal(&struct {
		Alias

		IsLeftInfinite  int `json:"is_left_infinite,omitempty"`
		IsRightInfinite int `json:"is_right_infinite,omitempty"`
	}{
		Alias: Alias(fi),

		IsLeftInfinite: func() int {
			for _, n := range []int{-1, 1} {
				if math.IsInf(fi.Start, n) {
					fi.Start = 0
					return n
				}
			}
			return 0
		}(),
		IsRightInfinite: func() int {
			for _, n := range []int{-1, 1} {
				if math.IsInf(fi.End, n) {
					fi.End = 0
					return n
				}
			}
			return 0
		}(),
	})
}

// UnmarshalJSON implements json.Unmarshaler
func (fi *Float64Interval) UnmarshalJSON(b []byte) error {
	type Alias Float64Interval
	aux := &struct {
		*Alias

		IsLeftInfinite  int `json:"is_left_infinite"`
		IsRightInfinite int `json:"is_right_infinite"`
	}{
		Alias: (*Alias)(fi),
	}

	if err := json.Unmarshal(b, &aux); err != nil {
		return err
	}

	if aux.IsLeftInfinite != 0 {
		fi.Start = math.Inf(aux.IsLeftInfinite)
	}

	if aux.IsRightInfinite != 0 {
		fi.End = math.Inf(aux.IsRightInfinite)
	}

	return nil
}
