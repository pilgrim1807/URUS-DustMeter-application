package time_helpers

import (
	"math"
	"time"

	"github.com/pkg/errors"
)

// PseudoInf returns positive pseudo-infinity local time.Time
// if sign >= 0, negative pseudo-infinity local time.Time if sign < 0.
//
//	PseudoInf(-1) is 1677-09-21T00:12:43.145224192Z in Local
//	PseudoInf(1)  is 2262-04-11T23:47:16.854775807Z in Local
//
// These are the extreme values where UnixNano works.
func PseudoInf(sign int) time.Time {
	nsec := int64(math.MaxInt64)

	if sign < 0 {
		nsec = math.MinInt64
	}

	return time.Unix(nsec/1e9, nsec%1e9)
}

// IsValidInPseudoInf reports whether the time.Time is in the range of
// PseudoInf(-1) to PseudoInf(1) inclusive.
func IsValidInPseudoInf(t time.Time) bool {
	return CheckValidInPseudoInf(t) == nil
}

// CheckValidInPseudoInf returns an error if the time.Time is
// out-of-range of PseudoInf(-1) to PseudoInf(1).
func CheckValidInPseudoInf(t time.Time) error {
	if t.Equal(ClampToPseudoInf(t)) {
		return nil
	}

	return errors.Errorf("time (%v) is out-of-range the pseudo-infinity [%v, %v]",
		t.Format(time.RFC3339Nano),
		PseudoInf(-1).Format(time.RFC3339Nano),
		PseudoInf(1).Format(time.RFC3339Nano),
	)
}

// ClampToPseudoInf returns the nearest pseudo-infinity local time.Time,
// if the Time value is out-of-range of PseudoInf(-1) to PseudoInf(1).
func ClampToPseudoInf(t time.Time) time.Time {
	if bound := PseudoInf(-1); t.Before(bound) {
		return bound
	}

	if bound := PseudoInf(1); t.After(bound) {
		return bound
	}

	return t
}
