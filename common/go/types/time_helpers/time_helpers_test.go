package time_helpers

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestWindowStartAfter(t *testing.T) {
	r := require.New(t)

	threeWks := 3 * 7 * 24 * time.Hour

	r.Equal(
		time.Date(2018, 1, 25, 0, 0, 0, 0, time.UTC),
		NextWindowStartAfter(
			time.Date(2018, 1, 25, 0, 0, 0, 0, time.UTC),
			WindowOfSize(threeWks),
			true,
		),
	)

	r.Equal(
		time.Date(2018, 2, 15, 0, 0, 0, 0, time.UTC),
		NextWindowStartAfter(
			time.Date(2018, 1, 25, 0, 0, 0, 0, time.UTC),
			WindowOfSize(threeWks),
			false,
		),
	)

	r.Equal(
		time.Date(2018, 3, 8, 0, 0, 0, 0, time.UTC),
		NextWindowStartAfter(
			time.Date(2018, 2, 16, 15, 0, 0, 0, time.UTC),
			WindowOfSize(threeWks),
			true,
		),
	)

}

func TestPrevWindowStartBefore(t *testing.T) {
	r := require.New(t)

	r.Equal(
		mkTime(10, 0, 0),
		PrevWindowStartBefore(
			mkTime(10, 0, 0),
			WindowOfSize(1*time.Hour),
			true,
		),
	)

	r.Equal(
		mkTime(9, 0, 0),
		PrevWindowStartBefore(
			mkTime(10, 0, 0),
			WindowOfSize(1*time.Hour),
			false,
		),
	)

	r.Equal(
		mkTime(10, 0, 0),
		PrevWindowStartBefore(
			mkTime(10, 1, 0),
			WindowOfSize(1*time.Hour),
			true,
		),
	)

	r.Equal(
		mkTime(10, 0, 0),
		PrevWindowStartBefore(
			mkTime(10, 1, 0),
			WindowOfSize(1*time.Hour),
			false,
		),
	)
}

func TestTrunc(t *testing.T) {
	cases := []struct {
		name string

		t time.Time
		w Window

		expRes time.Time
	}{
		{
			name: "20 min; no offset",

			t: mkTime(10, 21, 0),
			w: WindowOfSize(20 * time.Minute),

			expRes: mkTime(10, 20, 0),
		},
		{
			name: "20 min; big offset (bigger than window size) -1H",

			t: mkTime(10, 21, 0),
			w: WindowOfSize(20 * time.Minute).WithOffset(-1 * time.Hour),

			expRes: mkTime(10, 20, 0),
		},
		{
			name: "1 day; no offset",

			t: parseTm("2020-11-27T00:12:00Z"),
			w: WindowOfSize(24 * time.Hour),

			expRes: parseTm("2020-11-27T00:00:00Z"),
		},
		{
			name: "1 day; offset -12H",

			t: parseTm("2020-11-27T00:07:00+12:00"),
			w: WindowOfSize(24 * time.Hour).WithOffset(-12 * time.Hour),

			expRes: parseTm("2020-11-27T00:00:00+12:00"),
		},
		{
			name: "1 day; offset -12H (large hours value)",

			t: parseTm("2020-11-27T23:07:00+12:00"),
			w: WindowOfSize(24 * time.Hour).WithOffset(-12 * time.Hour),

			expRes: parseTm("2020-11-27T00:00:00+12:00"),
		},
		{
			name: "1 day; offset -03H",

			t: parseTm("2020-11-27T00:07:00+03:00"),
			w: WindowOfSize(24 * time.Hour).WithOffset(-3 * time.Hour),

			expRes: parseTm("2020-11-27T00:00:00+03:00"),
		},
		{
			name: "1 day; offset -03H (large hours value)",

			t: parseTm("2020-11-27T23:07:00+03:00"),
			w: WindowOfSize(24 * time.Hour).WithOffset(-3 * time.Hour),

			expRes: parseTm("2020-11-27T00:00:00+03:00"),
		},
		{
			name: "1 day; offset +03H",

			t: parseTm("2020-11-27T00:07:00-03:00"),
			w: WindowOfSize(24 * time.Hour).WithOffset(3 * time.Hour),

			expRes: parseTm("2020-11-27T00:00:00-03:00"),
		},
		{
			name: "3 weeks; no offset",

			t: time.Date(2018, 1, 25, 0, 0, 0, 0, time.UTC),
			w: WindowOfSize(3 * 7 * 24 * time.Hour),

			expRes: time.Date(2018, 1, 25, 0, 0, 0, 0, time.UTC),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			res := TruncUnix(tc.t, tc.w)
			r.Equal(tc.expRes, res)
		})
	}
}

func mkTime(h, m, s int) time.Time {
	return time.Date(2018, time.June, 26, h, m, s, 0, time.UTC)
}

func parseTm(tms string) time.Time {
	tm, err := time.Parse(time.RFC3339, tms)
	if err != nil {
		panic(err)
	}
	return tm
}
