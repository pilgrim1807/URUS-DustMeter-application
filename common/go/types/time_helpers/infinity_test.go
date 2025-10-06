package time_helpers

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestPseudoInf(t *testing.T) {
	r := require.New(t)

	// tmin-t1---presentTime---t2-tmax

	tmin := PseudoInf(-1)
	t1 := tmin.Add(1 * time.Nanosecond)
	r.True(tmin.Before(t1))
	r.Equal(int64(1), t1.UnixNano()-tmin.UnixNano())

	tmax := PseudoInf(1)
	t2 := tmax.Add(-1 * time.Nanosecond)
	r.True(t2.Before(tmax))
	r.Equal(int64(1), tmax.UnixNano()-t2.UnixNano())

	r.True(tmin.Before(tmax))

	presentTime := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	r.True(presentTime.After(tmin))
	r.True(presentTime.Before(tmax))
	r.Greater(presentTime.Sub(tmin), 100*365*24*time.Hour)
	r.Greater(tmax.Sub(presentTime), 100*365*24*time.Hour)
}

func TestIsValidInPseudoInf(t *testing.T) {
	tcs := []struct {
		give time.Time
		exp  bool
	}{
		{
			give: time.Date(1000, time.January, 1, 0, 0, 0, 0, time.UTC),
			exp:  false,
		},
		{
			give: time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC),
			exp:  true,
		},
		{
			give: PseudoInf(1),
			exp:  true,
		},
		{
			give: time.Date(3000, time.January, 1, 0, 0, 0, 0, time.UTC),
			exp:  false,
		},
	}

	for _, tc := range tcs {
		t.Run("", func(t *testing.T) {
			r := require.New(t)
			got := IsValidInPseudoInf(tc.give)
			r.Equal(tc.exp, got)
		})
	}
}

func TestCheckValidInPseudoInf(t *testing.T) {
	tcs := []struct {
		give            time.Time
		expErrSubstring string
	}{
		{
			give:            time.Date(1000, time.January, 1, 0, 0, 0, 0, time.UTC),
			expErrSubstring: "is out-of-range the pseudo-infinity",
		},
		{
			give: time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			give: PseudoInf(1),
		},
		{
			give:            time.Date(3000, time.January, 1, 0, 0, 0, 0, time.UTC),
			expErrSubstring: "is out-of-range the pseudo-infinity",
		},
	}

	for _, tc := range tcs {
		t.Run("", func(t *testing.T) {
			r := require.New(t)
			err := CheckValidInPseudoInf(tc.give)
			if tc.expErrSubstring == "" {
				r.NoError(err)
			} else {
				r.Error(err)
				r.ErrorContains(err, tc.expErrSubstring)
			}
		})
	}
}

func TestClampToPseudoInf(t *testing.T) {
	tcs := []struct {
		give time.Time
		exp  time.Time
	}{
		{
			give: time.Date(1000, time.January, 1, 0, 0, 0, 0, time.UTC),
			exp:  PseudoInf(-1),
		},
		{
			give: time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC),
			exp:  time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			give: PseudoInf(1),
			exp:  PseudoInf(1),
		},
		{
			give: time.Date(3000, time.January, 1, 0, 0, 0, 0, time.UTC),
			exp:  PseudoInf(1),
		},
	}

	for _, tc := range tcs {
		t.Run("", func(t *testing.T) {
			r := require.New(t)
			got := ClampToPseudoInf(tc.give)
			r.Equal(tc.exp, got)
		})
	}
}
