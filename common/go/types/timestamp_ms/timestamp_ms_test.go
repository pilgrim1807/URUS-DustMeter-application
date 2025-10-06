package tsms

import (
	"errors"
	"testing"
	"time"

	"github.com/gocql/gocql"
	"github.com/stretchr/testify/require"

	th "urus.city/common/go/types/time_helpers"
)

func TestTimestampMSFromTime(t *testing.T) {
	r := require.New(t)

	ts := FromTime(time.Date(2019, 01, 13, 11, 12, 13, 0, time.UTC))
	r.Equal(1547377933000, ts.Int())
	r.Equal("2019-01-13T11:12:13Z", ts.Time().Format(time.RFC3339))
}

func TestTimestampMSFromUnixTimestamp(t *testing.T) {
	r := require.New(t)

	ts := FromUnixTimestamp(1591074376)
	r.Equal(1591074376000, ts.Int())
	r.Equal("2020-06-02T05:06:16Z", ts.Time().Format(time.RFC3339))
}

func TestTimestampMSFromUnixNano(t *testing.T) {
	r := require.New(t)

	ts := FromUnixNano(1591074695227746000)
	r.Equal(1591074695227, ts.Int())
	r.Equal("2020-06-02T05:11:35Z", ts.Time().Format(time.RFC3339))
}

func TestTimestampMSFromRFC3339String(t *testing.T) {
	r := require.New(t)

	type testCase struct {
		name   string
		in     string
		expOut int64
		expErr error
	}

	tcs := []testCase{
		{
			name:   "normal rfc3339 ts",
			in:     "2019-01-02T03:04:05Z",
			expOut: 1546398245000,
		},
		{
			name:   "rfc3339 ts with tz",
			in:     "2019-01-02T06:04:05+03:00",
			expOut: 1546398245000,
		},
		{
			name:   "not even like a timestamp",
			in:     "blah",
			expErr: errors.New(`parsing time "blah" as "2006-01-02T15:04:05Z07:00": cannot parse "blah" as "2006"`),
		},
	}

	for _, tc := range tcs {
		ts, err := FromRFC3339String(tc.in)
		if tc.expErr == nil {
			r.NoError(err, tc.name)
			r.Equal(tc.expOut, ts.Int64(), tc.name)
		} else {
			r.Error(err)
			r.EqualError(tc.expErr, err.Error())
		}
	}
}

func TestTrunc(t *testing.T) {
	r := require.New(t)

	tsms, err := FromRFC3339String("2020-01-20T13:14:15Z")
	r.NoError(err)

	tr := tsms.Trunc(1 * time.Minute)
	r.Equal("2020-01-20T13:14:00Z", tr.Time().Format(time.RFC3339))

	tr = tsms.Trunc(1 * time.Hour)
	r.Equal("2020-01-20T13:00:00Z", tr.Time().Format(time.RFC3339))

	tr = tsms.Trunc(24 * time.Hour)
	r.Equal("2020-01-20T00:00:00Z", tr.Time().Format(time.RFC3339))
}

func TestTruncByWindow(t *testing.T) {
	r := require.New(t)

	tsms, err := FromRFC3339String("2020-01-20T13:14:15Z")
	r.NoError(err)

	tr := tsms.TruncByWindow(th.
		WindowOfSize(20 * time.Minute).
		WithOffset(0 * time.Minute),
	)
	r.Equal("2020-01-20T13:00:00Z", tr.Time().Format(time.RFC3339))

	tr = tsms.TruncByWindow(th.
		WindowOfSize(24 * time.Hour).
		WithTimezoneOffset(1 * time.Hour),
	)
	r.Equal("2020-01-19T23:00:00Z", tr.Time().Format(time.RFC3339))
}

func TestAdd(t *testing.T) {
	r := require.New(t)

	tsms := FromMilliseconds(1000)

	res := tsms.Add(-100*time.Millisecond - 5000*time.Nanosecond)
	r.Equal(FromMilliseconds(900), res)
}

func TestUnix(t *testing.T) {
	r := require.New(t)

	tsms, err := FromRFC3339String("2020-01-20T13:14:15Z")
	r.NoError(err)

	r.Equal(int64(1579526055), tsms.Unix())
}

func TestRepresentationInt(t *testing.T) {
	r := require.New(t)

	tsms, err := FromRFC3339String("2020-01-20T13:14:15Z")
	r.NoError(err)

	r.IsType(*(new(int)), tsms.Int())
	r.Equal(int(1579526055000), tsms.Int())
}

func TestRepresentationInt64(t *testing.T) {
	r := require.New(t)

	tsms, err := FromRFC3339String("2020-01-20T13:14:15Z")
	r.NoError(err)

	r.IsType(*(new(int64)), tsms.Int64())
	r.Equal(int64(1579526055000), tsms.Int64())
}

func TestRepresentationFloat64(t *testing.T) {
	r := require.New(t)

	tsms, err := FromRFC3339String("2020-01-20T13:14:15Z")
	r.NoError(err)

	r.IsType(*(new(float64)), tsms.Float64())
	r.Equal(float64(1579526055000.0), tsms.Float64())
}

func TestUnmarshalJSON(t *testing.T) {
	r := require.New(t)

	var tms TimestampMS
	err := tms.UnmarshalJSON([]byte(`1578924916000`))
	r.NoError(err)

	r.Equal(1578924916000, tms.Int())
}

func TestMarshalJSON(t *testing.T) {
	r := require.New(t)

	tsms, err := FromRFC3339String("2020-01-20T13:14:15Z")
	r.NoError(err)

	out, err := tsms.MarshalJSON()
	r.NoError(err)

	r.Equal(`1579526055000`, string(out))
}

func TestUnmarshalCQL(t *testing.T) {
	r := require.New(t)

	var tsms TimestampMS
	err := tsms.UnmarshalCQL(gocql.NewNativeType(0x000B, gocql.TypeTimestamp, "blah"), []byte{0x0, 0x0, 0x1, 0x6f, 0xc3, 0x16, 0xe4, 0x58})
	r.NoError(err)
	r.Equal("2020-01-20T13:14:15Z", tsms.Time().Format(time.RFC3339))

	err = tsms.UnmarshalCQL(gocql.NewNativeType(0x0012, gocql.TypeTime, "blah"), []byte{0x0, 0x0, 0x1, 0x6f, 0xc3, 0x16, 0xe4, 0x58})
	r.NoError(err)
	r.Equal("2020-01-20T13:14:15Z", tsms.Time().Format(time.RFC3339))
}

func TestMarshalCQL(t *testing.T) {
	r := require.New(t)

	tsms, err := FromRFC3339String("2020-01-20T13:14:15Z")
	r.NoError(err)

	out, err := tsms.MarshalCQL(gocql.NewNativeType(0x000B, gocql.TypeTimestamp, "blah"))
	r.NoError(err)
	r.Equal([]byte{0x0, 0x0, 0x1, 0x6f, 0xc3, 0x16, 0xe4, 0x58}, out)

	out, err = tsms.MarshalCQL(gocql.NewNativeType(0x0012, gocql.TypeTime, "blah"))
	r.NoError(err)
	r.Equal([]byte{0x0, 0x0, 0x1, 0x6f, 0xc3, 0x16, 0xe4, 0x58}, out)
}

func BenchmarkMarhshalJSON(b *testing.B) {
	tms, err := FromRFC3339String("2020-01-02T13:14:15Z")
	if err != nil {
		panic(err)
	}

	for i := 0; i < b.N; i++ {
		_, _ = tms.MarshalJSON()
	}
}

func BenchmarkUnmarhshalJSON(b *testing.B) {
	in := []byte(`1547377933000`)
	var tsms TimestampMS
	for i := 0; i < b.N; i++ {
		_ = tsms.UnmarshalJSON(in)
	}
}
