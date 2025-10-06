// Package timezone provide primitives for working with timezones
//
// provides the following benefits:
// - it's fully standalone and doesn't rely on tzdata system package
// - it works perfectly with JSON and flags
//
package timezone

import (
	"encoding/json"
	"flag"
	"fmt"
	"strconv"
	"time"

	"github.com/pkg/errors"
)

var _ tz = (*Timezone)(nil)

// tz interface here is just for easier verification ^
// Here's why it's private and type is public
//
type tz interface {
	flag.Getter
	flag.Value
	fmt.Stringer
	json.Marshaler
	json.Unmarshaler

	Name() string
	Base() string
	Offset() time.Duration
	OffsetUTC() time.Duration
	TimeIn(time.Time) time.Time
	UnixTimeIn(t int64) time.Time
}

// Timezone type
type Timezone struct {
	name   string
	base   string
	offset time.Duration
}

// NewFromString creates new Timezone from string definition
func NewFromString(s string) (Timezone, error) {
	tz := Timezone{}
	return tz, tz.load(s)
}

// MustNewFromString does exactly the same as NewFromString with the only difference:
// it panics on error instead of returning error
func MustNewFromString(s string) Timezone {
	tz, err := NewFromString(s)
	if err != nil {
		panic(err)
	}
	return tz
}

// NewFromTime gathers timezone data from time.Time type
func NewFromTime(t time.Time) (Timezone, error) {
	tzname, tOffset := t.Zone()
	if tzname == "" {
		tzname = "UTC"
	}

	base, offset, err := parseTimezoneName(tzname)
	if err != nil {
		return Timezone{}, err
	}

	return Timezone{
		name:   tzname,
		base:   base,
		offset: time.Duration(offset + time.Duration(tOffset*1e9)),
	}, nil
}

// MustNewFromTime does exactly the same as NewFromTime with the only difference:
// it panics on error instead of returning error
func MustNewFromTime(t time.Time) Timezone {
	tz, err := NewFromTime(t)
	if err != nil {
		panic(err)
	}
	return tz
}

// Base returns the timezone base i.e. the timezone it's based on
// for instance for timezone UTC Base() will return "UTC" exactly like
// it does for UTC+3, UTC+0500, UTC+1100
func (tz Timezone) Base() string {
	return tz.base
}

// Get implements flag.Getter interface
func (tz Timezone) Get() interface{} {
	return tz.String()
}

// MarshalJSON implements MarshalJSON interface
func (tz Timezone) MarshalJSON() ([]byte, error) {
	return []byte(strconv.Quote(tz.String())), nil
}

// Name returns timezone name which is usually how it was provided
// on construction like UTC+3
func (tz Timezone) Name() string {
	return tz.name
}

// Offset returns timezone offset from base
func (tz Timezone) Offset() time.Duration {
	return tz.offset
}

// OffsetUTC returns timezone offset from UTC
func (tz Timezone) OffsetUTC() time.Duration {
	return tz.offset + tzdatabase[tz.base]
}

// Set implements flag.Value interface
func (tz *Timezone) Set(s string) error {
	return tz.load(s)
}

// String implements fmt.Stringer interface
func (tz *Timezone) String() string {
	return tz.name
}

// TimeIn returns time.Time with location data set from the time passed
func (tz Timezone) TimeIn(t time.Time) time.Time {
	loc := time.FixedZone(tz.name, int(tz.OffsetUTC()/1e9))
	return t.In(loc)
}

// UnixTimeIn returns time.Time with location data set from the Unix timestamp passed
func (tz Timezone) UnixTimeIn(t int64) time.Time {
	ts := time.Unix(t, 0).UTC()
	return tz.TimeIn(ts)
}

// UnmarshalJSON implements json.Unmarhsaler
func (tz *Timezone) UnmarshalJSON(in []byte) error {
	s, err := strconv.Unquote(string(in))
	if err != nil {
		return err
	}

	return tz.load(s)
}

func (tz *Timezone) load(s string) error {
	base, offset, err := parseTimezoneName(s)
	if err != nil {
		return err
	}

	if _, ok := tzdatabase[base]; !ok {
		return errors.Errorf("unknown base timezone: %s", base)
	}

	tz.name = s
	tz.base = base
	tz.offset = offset
	return nil
}
