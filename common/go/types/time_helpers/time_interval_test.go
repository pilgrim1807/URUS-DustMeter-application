package time_helpers

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestIntervalAlign(t *testing.T) {
	cases := []struct {
		name string

		in     TimeInterval
		window Window
		exp    TimeInterval
	}{
		{
			in: TimeInterval{
				Start:       mkTime(10, 21, 0),
				End:         mkTime(11, 5, 0),
				IsLeftOpen:  false,
				IsRightOpen: false,
			},
			window: WindowOfSize(20 * time.Minute),

			exp: TimeInterval{
				Start:       mkTime(10, 40, 0),
				End:         mkTime(11, 20, 0),
				IsLeftOpen:  false,
				IsRightOpen: true,
			},
		},
		{
			in: TimeInterval{
				Start:       mkTime(10, 20, 0),
				End:         mkTime(11, 5, 0),
				IsLeftOpen:  false,
				IsRightOpen: false,
			},
			window: WindowOfSize(20 * time.Minute),

			exp: TimeInterval{
				Start:       mkTime(10, 20, 0),
				End:         mkTime(11, 20, 0),
				IsLeftOpen:  false,
				IsRightOpen: true,
			},
		},
		{
			in: TimeInterval{
				Start:       mkTime(10, 20, 0),
				End:         mkTime(11, 5, 0),
				IsLeftOpen:  true,
				IsRightOpen: false,
			},
			window: WindowOfSize(20 * time.Minute),

			exp: TimeInterval{
				Start:       mkTime(10, 40, 0),
				End:         mkTime(11, 20, 0),
				IsLeftOpen:  false,
				IsRightOpen: true,
			},
		},
		{
			in: TimeInterval{
				Start:       mkTime(10, 20, 0),
				End:         mkTime(11, 20, 0),
				IsLeftOpen:  true,
				IsRightOpen: true,
			},
			window: WindowOfSize(20 * time.Minute),

			exp: TimeInterval{
				Start:       mkTime(10, 40, 0),
				End:         mkTime(11, 20, 0),
				IsLeftOpen:  false,
				IsRightOpen: true,
			},
		},

		// window anchor at the end

		{
			in: TimeInterval{
				Start:       mkTime(10, 21, 0),
				End:         mkTime(11, 5, 0),
				IsLeftOpen:  false,
				IsRightOpen: false,
			},
			window: WindowOfSize(20 * time.Minute).WithAnchorAtEnd(true),

			exp: TimeInterval{
				Start:       mkTime(10, 20, 0),
				End:         mkTime(11, 00, 0),
				IsLeftOpen:  false,
				IsRightOpen: true,
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			res := tc.in.AlignedTo(tc.window)
			r.Equal(tc.exp, res)
		})
	}
}

func TestIntervalTrim(t *testing.T) {
	r := require.New(t)

	testCases := []struct {
		in        TimeInterval
		trimPoint time.Time
		expOut    TimeInterval
	}{
		// point somewhere in the middle
		{
			in: TimeInterval{
				Start:       mkTime(10, 21, 0),
				End:         mkTime(11, 5, 0),
				IsLeftOpen:  false,
				IsRightOpen: false,
			},
			trimPoint: mkTime(11, 0, 0),
			expOut: TimeInterval{
				Start:       mkTime(10, 21, 0),
				End:         mkTime(11, 0, 0),
				IsLeftOpen:  false,
				IsRightOpen: true,
			},
		},
		// point at the border
		{
			in: TimeInterval{
				Start:       mkTime(10, 21, 0),
				End:         mkTime(11, 5, 0),
				IsLeftOpen:  false,
				IsRightOpen: false,
			},
			trimPoint: mkTime(11, 5, 0),
			expOut: TimeInterval{
				Start:       mkTime(10, 21, 0),
				End:         mkTime(11, 5, 0),
				IsLeftOpen:  false,
				IsRightOpen: true,
			},
		},
		// point at the front border
		{
			in: TimeInterval{
				Start:       mkTime(10, 21, 0),
				End:         mkTime(11, 5, 0),
				IsLeftOpen:  false,
				IsRightOpen: false,
			},
			trimPoint: mkTime(10, 21, 0),
			expOut:    NewEmptyInterval(),
		},
		// point outside (after)
		{
			in: TimeInterval{
				Start:       mkTime(10, 21, 0),
				End:         mkTime(11, 5, 0),
				IsLeftOpen:  false,
				IsRightOpen: false,
			},
			trimPoint: mkTime(12, 0, 0),
			expOut: TimeInterval{
				Start:       mkTime(10, 21, 0),
				End:         mkTime(11, 5, 0),
				IsLeftOpen:  false,
				IsRightOpen: false,
			},
		},
		// point outside (before)
		{
			in: TimeInterval{
				Start:       mkTime(10, 21, 0),
				End:         mkTime(11, 5, 0),
				IsLeftOpen:  false,
				IsRightOpen: false,
			},
			trimPoint: mkTime(9, 0, 0),
			expOut:    NewEmptyInterval(),
		},
	}

	for _, tc := range testCases {
		res := tc.in.TrimAfter(tc.trimPoint)
		r.Equal(tc.expOut, res)
	}
}

func TestIntervalIncludes(t *testing.T) {
	testCases := []struct {
		name string

		in TimeInterval
		p  time.Time

		expRes bool
	}{
		{
			name: "point somewhere in the middle",

			in: NewRightOpenInterval(mkTime(10, 0, 0), mkTime(11, 0, 0)),
			p:  mkTime(10, 30, 0),

			expRes: true,
		},
		{
			name: "point somewhere in the middle (closed)",

			in: NewRightOpenInterval(mkTime(10, 0, 0), mkTime(11, 0, 0)),
			p:  mkTime(10, 30, 0),

			expRes: true,
		},
		{
			name: "point at the right (open) bound",

			in: NewRightOpenInterval(mkTime(10, 0, 0), mkTime(11, 0, 0)),
			p:  mkTime(11, 0, 0),

			expRes: false,
		},
		{
			name: "point at the right (closed) bound",

			in: NewClosedInterval(mkTime(10, 0, 0), mkTime(11, 0, 0)),
			p:  mkTime(11, 0, 0),

			expRes: true,
		},
		{
			name: "point at the left (open) bound",

			in: NewLeftOpenInterval(mkTime(10, 0, 0), mkTime(11, 0, 0)),
			p:  mkTime(10, 0, 0),

			expRes: false,
		},
		{
			name: "point at the left (closed) bound",

			in: NewClosedInterval(mkTime(10, 0, 0), mkTime(11, 0, 0)),
			p:  mkTime(10, 0, 0),

			expRes: true,
		},
		{
			name: "point outside to the left",

			in: NewClosedInterval(mkTime(10, 0, 0), mkTime(11, 0, 0)),
			p:  mkTime(9, 0, 0),

			expRes: false,
		},
		{
			name: "point outside to the right",

			in: NewClosedInterval(mkTime(10, 0, 0), mkTime(11, 0, 0)),
			p:  mkTime(12, 0, 0),

			expRes: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			res := tc.in.Includes(tc.p)
			r.Equal(tc.expRes, res)
		})
	}
}

func TestIntervalPartsRelativeTo(t *testing.T) {
	testCases := []struct {
		name string
		in   TimeInterval
		p    time.Time

		expLeft, expRight TimeInterval
	}{
		{
			name: "point somewhere in the middle",

			in: NewRightOpenInterval(mkTime(10, 0, 0), mkTime(11, 0, 0)),
			p:  mkTime(10, 30, 0),

			expLeft:  NewRightOpenInterval(mkTime(10, 0, 0), mkTime(10, 30, 0)),
			expRight: NewRightOpenInterval(mkTime(10, 30, 0), mkTime(11, 0, 0)),
		},
		{
			name: "point at the right (open) bound",

			in: NewRightOpenInterval(mkTime(10, 0, 0), mkTime(11, 0, 0)),
			p:  mkTime(11, 0, 0),

			expLeft:  NewRightOpenInterval(mkTime(10, 0, 0), mkTime(11, 0, 0)),
			expRight: NewEmptyInterval(),
		},
		{
			name: "point at the right (closed) bound",

			in: NewClosedInterval(mkTime(10, 0, 0), mkTime(11, 0, 0)),
			p:  mkTime(11, 0, 0),

			expLeft:  NewRightOpenInterval(mkTime(10, 0, 0), mkTime(11, 0, 0)),
			expRight: NewSinglePointInterval(mkTime(11, 0, 0)),
		},
		{
			name: "point at the left (open) bound",

			in: NewLeftOpenInterval(mkTime(10, 0, 0), mkTime(11, 0, 0)),
			p:  mkTime(10, 0, 0),

			expLeft:  NewEmptyInterval(),
			expRight: NewLeftOpenInterval(mkTime(10, 0, 0), mkTime(11, 0, 0)),
		},
		{
			name: "point at the left (closed) bound",

			in: NewClosedInterval(mkTime(10, 0, 0), mkTime(11, 0, 0)),
			p:  mkTime(10, 0, 0),

			expLeft:  NewEmptyInterval(),
			expRight: NewClosedInterval(mkTime(10, 0, 0), mkTime(11, 0, 0)),
		},
		{
			name: "point outside to the right",

			in: NewClosedInterval(mkTime(10, 0, 0), mkTime(11, 0, 0)),
			p:  mkTime(9, 0, 0),

			expLeft:  NewEmptyInterval(),
			expRight: NewClosedInterval(mkTime(10, 0, 0), mkTime(11, 0, 0)),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			left, right := tc.in.PartsRelativeTo(tc.p)
			r.Equal(tc.expLeft, left, "left exp: %s\ngot: %v", tc.expLeft, left)
			r.Equal(tc.expRight, right, "right exp: %s\ngot: %v", tc.expRight, right)
		})
	}
}

func TestSplitIntoMaxDurationChunks(t *testing.T) {
	sz := 1 * time.Hour

	testCases := []struct {
		name string
		in   TimeInterval

		expRes []TimeInterval
	}{
		{
			name: "empty interval",

			in: NewEmptyInterval(),

			expRes: []TimeInterval{
				NewEmptyInterval(),
			},
		},
		{
			name: "interval is shorter",

			in: NewOpenInterval(mkTime(10, 10, 0), mkTime(11, 0, 0)),

			expRes: []TimeInterval{
				NewOpenInterval(mkTime(10, 10, 0), mkTime(11, 0, 0)),
			},
		},
		{
			name: "common case, split into 3 pieces 0 (]",

			in: NewLeftOpenInterval(mkTime(8, 10, 0), mkTime(11, 0, 0)),

			expRes: []TimeInterval{
				NewOpenInterval(mkTime(8, 10, 0), mkTime(9, 10, 0)),
				NewRightOpenInterval(mkTime(9, 10, 0), mkTime(10, 10, 0)),
				NewClosedInterval(mkTime(10, 10, 0), mkTime(11, 0, 0)),
			},
		},
		{
			name: "common case, split into 3 pieces 0 [)",

			in: NewRightOpenInterval(mkTime(8, 10, 0), mkTime(11, 0, 0)),

			expRes: []TimeInterval{
				NewRightOpenInterval(mkTime(8, 10, 0), mkTime(9, 10, 0)),
				NewRightOpenInterval(mkTime(9, 10, 0), mkTime(10, 10, 0)),
				NewRightOpenInterval(mkTime(10, 10, 0), mkTime(11, 0, 0)),
			},
		},
		{
			name: "exact size (1x) - (]",

			in: NewLeftOpenInterval(mkTime(8, 10, 0), mkTime(9, 10, 0)),

			expRes: []TimeInterval{
				NewLeftOpenInterval(mkTime(8, 10, 0), mkTime(9, 10, 0)),
			},
		},
		{
			name: "exact size (1x) - [)",

			in: NewRightOpenInterval(mkTime(8, 10, 0), mkTime(9, 10, 0)),

			expRes: []TimeInterval{
				NewRightOpenInterval(mkTime(8, 10, 0), mkTime(9, 10, 0)),
			},
		},
		{
			name: "exact size (2x) - []",

			in: NewClosedInterval(mkTime(8, 10, 0), mkTime(10, 10, 0)),

			expRes: []TimeInterval{
				NewRightOpenInterval(mkTime(8, 10, 0), mkTime(9, 10, 0)),
				NewClosedInterval(mkTime(9, 10, 0), mkTime(10, 10, 0)),
			},
		},
		{
			name: "exact size (2x) - ()",

			in: NewOpenInterval(mkTime(8, 10, 0), mkTime(10, 10, 0)),

			expRes: []TimeInterval{
				NewOpenInterval(mkTime(8, 10, 0), mkTime(9, 10, 0)),
				NewRightOpenInterval(mkTime(9, 10, 0), mkTime(10, 10, 0)),
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			res := tc.in.SplitIntoMaxDurationChunks(sz)
			r.Equal(tc.expRes, res)
		})
	}
}

func TestWindowsSpan(t *testing.T) {
	r := require.New(t)

	threeWks := 3 * 7 * 24 * time.Hour

	intvl := TimeInterval{
		Start:       time.Date(2018, 1, 25, 0, 0, 0, 0, time.UTC),
		End:         time.Date(2018, 3, 8, 0, 0, 0, 0, time.UTC),
		IsLeftOpen:  false,
		IsRightOpen: false,
	}
	exp := []time.Time{
		time.Date(2018, 1, 25, 0, 0, 0, 0, time.UTC),
		time.Date(2018, 2, 15, 0, 0, 0, 0, time.UTC),
		time.Date(2018, 3, 8, 0, 0, 0, 0, time.UTC),
	}
	r.Equal(exp, intvl.WindowsSpan(WindowOfSize(threeWks)))

	intvl = TimeInterval{
		Start:       time.Date(2018, 1, 25, 0, 0, 0, 0, time.UTC),
		End:         time.Date(2018, 3, 8, 0, 0, 0, 0, time.UTC),
		IsLeftOpen:  false,
		IsRightOpen: true,
	}
	exp = []time.Time{
		time.Date(2018, 1, 25, 0, 0, 0, 0, time.UTC),
		time.Date(2018, 2, 15, 0, 0, 0, 0, time.UTC),
	}
	r.Equal(exp, intvl.WindowsSpan(WindowOfSize(threeWks)))

	intvl = TimeInterval{
		Start:       time.Date(2018, 1, 25, 0, 0, 0, 0, time.UTC),
		End:         time.Date(2018, 3, 8, 0, 0, 0, 0, time.UTC),
		IsLeftOpen:  true,
		IsRightOpen: false,
	}
	exp = []time.Time{
		time.Date(2018, 1, 25, 0, 0, 0, 0, time.UTC),
		time.Date(2018, 2, 15, 0, 0, 0, 0, time.UTC),
		time.Date(2018, 3, 8, 0, 0, 0, 0, time.UTC),
	}
	r.Equal(exp, intvl.WindowsSpan(WindowOfSize(threeWks)))

	intvl = TimeInterval{
		Start:       time.Date(2018, 1, 25, 0, 0, 0, 0, time.UTC),
		End:         time.Date(2018, 3, 8, 0, 0, 0, 0, time.UTC),
		IsLeftOpen:  true,
		IsRightOpen: true,
	}
	exp = []time.Time{
		time.Date(2018, 1, 25, 0, 0, 0, 0, time.UTC),
		time.Date(2018, 2, 15, 0, 0, 0, 0, time.UTC),
	}
	r.Equal(exp, intvl.WindowsSpan(WindowOfSize(threeWks)))
}

func TestEqual(t *testing.T) {
	cases := []struct {
		name string

		a, b TimeInterval

		expEq bool
	}{
		{
			name: "created equal",

			a: TimeInterval{
				IsLeftOpen:  true,
				IsRightOpen: false,

				Start: mkTime(10, 10, 0),
				End:   mkTime(12, 10, 0),
			},

			b: TimeInterval{
				IsLeftOpen:  true,
				IsRightOpen: false,

				Start: mkTime(10, 10, 0),
				End:   mkTime(12, 10, 0),
			},

			expEq: true,
		},
		{
			name: "different timezones",

			a: TimeInterval{
				IsLeftOpen:  true,
				IsRightOpen: false,

				Start: mkTime(10, 10, 0).In(time.UTC),
				End:   mkTime(12, 10, 0).In(time.UTC),
			},

			b: TimeInterval{
				IsLeftOpen:  true,
				IsRightOpen: false,

				Start: mkTime(10, 10, 0).In(time.FixedZone("MSK", 3*3600)),
				End:   mkTime(12, 10, 0).In(time.FixedZone("MSK", 3*3600)),
			},

			expEq: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			r.Equal(tc.expEq, tc.a.Equal(tc.b), "%v != %v", tc.a, tc.b)
		})
	}
}

func TestIsEmpty(t *testing.T) {
	cases := []struct {
		name string

		ti TimeInterval

		expEmpty bool
	}{
		{
			name: "simple empty case",

			ti: TimeInterval{
				IsLeftOpen:  true,
				IsRightOpen: false,

				Start: mkTime(10, 10, 0),
				End:   mkTime(10, 10, 0),
			},

			expEmpty: true,
		},
		{
			name: "simple empty case (different tz)",

			ti: TimeInterval{
				IsLeftOpen:  true,
				IsRightOpen: false,

				Start: mkTime(10, 10, 0).In(time.UTC),
				End:   mkTime(10, 10, 0).In(time.FixedZone("MSK", 3*3600)),
			},

			expEmpty: true,
		},
		{
			name: "regular interval",

			ti: TimeInterval{
				IsLeftOpen:  true,
				IsRightOpen: true,

				Start: mkTime(10, 10, 0),
				End:   mkTime(10, 11, 0),
			},

			expEmpty: false,
		},
		{
			name: "single-valued interval",

			ti: TimeInterval{
				IsLeftOpen:  false,
				IsRightOpen: false,

				Start: mkTime(10, 10, 0),
				End:   mkTime(10, 10, 0),
			},

			expEmpty: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			r.Equal(tc.expEmpty, tc.ti.IsEmpty(), "%v emptiness is unexpected", tc.ti)
		})
	}
}

func TestLengthNano(t *testing.T) {
	tcs := []struct {
		name string
		give TimeInterval
		exp  time.Duration
	}{
		{
			name: "[5,7]",
			give: TimeInterval{
				Start:       time.Unix(0, 5),
				End:         time.Unix(0, 7),
				IsLeftOpen:  false,
				IsRightOpen: false,
			},
			exp: 2,
		},
		{
			name: "[5,7)",
			give: TimeInterval{
				Start:       time.Unix(0, 5),
				End:         time.Unix(0, 7),
				IsLeftOpen:  false,
				IsRightOpen: true,
			},
			exp: 2,
		},
		{
			name: "(5,7]",
			give: TimeInterval{
				Start:       time.Unix(0, 5),
				End:         time.Unix(0, 7),
				IsLeftOpen:  true,
				IsRightOpen: false,
			},
			exp: 2,
		},
		{
			name: "(5,7)",
			give: TimeInterval{
				Start:       time.Unix(0, 5),
				End:         time.Unix(0, 7),
				IsLeftOpen:  true,
				IsRightOpen: true,
			},
			exp: 2,
		},
		{
			name: "[8,8]",
			give: TimeInterval{
				Start:       time.Unix(0, 8),
				End:         time.Unix(0, 8),
				IsLeftOpen:  false,
				IsRightOpen: false,
			},
			exp: 0,
		},
		{
			name: "[9,1]",
			give: TimeInterval{
				Start:       time.Unix(0, 9),
				End:         time.Unix(0, 1),
				IsLeftOpen:  false,
				IsRightOpen: false,
			},
			exp: 0,
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			got := tc.give.ApproxDuration()
			r.Equal(tc.exp, got)
		})
	}
}
