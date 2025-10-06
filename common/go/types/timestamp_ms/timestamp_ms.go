package tsms

import (
	"encoding/json"
	"strconv"
	"time"

	th "urus.city/common/go/types/time_helpers"

	"github.com/gocql/gocql"
)

var (
	_ json.Marshaler    = (*TimestampMS)(nil)
	_ json.Unmarshaler  = (*TimestampMS)(nil)
	_ gocql.Marshaler   = (*TimestampMS)(nil)
	_ gocql.Unmarshaler = (*TimestampMS)(nil)
)

// TimestampMS represents Unix timestamp in milliseconds
type TimestampMS int64

// FromTime constructs TimestampMS from time.Time
func FromTime(t time.Time) TimestampMS {
	return TimestampMS(t.UnixNano() / 1e6)
}

// FromUnixTimestamp allows to construct TimestampMS from Unix timestamp (seconds from 1.1.1970)
func FromUnixTimestamp(t int64) TimestampMS {
	return TimestampMS(t * 1e3)
}

// FromUnixNano constructs TimestampMS from Unix timestamp in nanoseconds
// NOTE: it will truncate nanoseconds to milliseconds
func FromUnixNano(t int64) TimestampMS {
	return TimestampMS(t / 1e6)
}

// FromRFC3339String constructs TimestampMS from string with timestamp in RFC3339 timestamp
func FromRFC3339String(s string) (TimestampMS, error) {
	ts, err := time.Parse(time.RFC3339, s)
	return FromTime(ts), err
}

// FromMilliseconds constructs TimestampMS from unix timestamp in milliseconds (int64)
func FromMilliseconds(t int64) TimestampMS {
	return TimestampMS(t)
}

// Time returns time.Time representation
func (tms TimestampMS) Time() time.Time {
	return time.Unix(0, int64(tms)*1e6).UTC()
}

// Int64 representation
func (tms TimestampMS) Int64() int64 {
	return int64(tms)
}

// Int representation
func (tms TimestampMS) Int() int {
	return int(tms)
}

// Float64 representation
func (tms TimestampMS) Float64() float64 {
	return float64(tms)
}

// Trunc returns truncated timestamp(ms) by duration
func (tms TimestampMS) Trunc(td time.Duration) TimestampMS {
	dtMillis := int64(td.Nanoseconds() / 1e6)
	tMillis := tms.Int64()
	return FromUnixNano(dtMillis * (tMillis / dtMillis) * 1e6)
}

// TruncByWindow returns truncated timestamp(ms) by window
func (tms TimestampMS) TruncByWindow(window th.Window) TimestampMS {
	sizeMS := TimestampMS(window.Size.Milliseconds())
	offsetMS := TimestampMS(window.Offset.Milliseconds())

	return tms - (tms-offsetMS)%sizeMS
}

// Add returns tms + dt milliseconds
// NB: the micro- and nano- seconds are lost
func (tms TimestampMS) Add(dt time.Duration) TimestampMS {
	return TimestampMS(int64(tms) + dt.Milliseconds())
}

// Unix returns unix timestamp representation (in seconds)
func (tms TimestampMS) Unix() int64 {
	return int64(tms / 1e3)
}

// MarshalJSON impelements json.Marshaler interface
func (tms TimestampMS) MarshalJSON() ([]byte, error) {
	return []byte(strconv.FormatInt(tms.Int64(), 10)), nil
}

// UnmarshalJSON implements json.Unmarshaler interface
func (tms *TimestampMS) UnmarshalJSON(src []byte) error {
	i, err := strconv.ParseInt(string(src), 10, 64)
	if err != nil {
		return err
	}
	*tms = FromMilliseconds(i)
	return nil
}

// UnmarshalCQL implements gocql.Unmarshaler
func (tms *TimestampMS) UnmarshalCQL(info gocql.TypeInfo, data []byte) error {
	var v int64
	err := gocql.Unmarshal(info, data, &v)
	if err != nil {
		return err
	}
	*tms = TimestampMS(v)
	return nil
}

// MarshalCQL implements gocql.Marshaler
func (tms TimestampMS) MarshalCQL(ti gocql.TypeInfo) ([]byte, error) {
	return gocql.Marshal(ti, tms.Int64())
}
