package time_helpers

import (
	"time"
)

// Window represents time window params used by windowing-related functions like
// Trunc(), BucketByTime(), etc
type Window struct {
	Size        time.Duration
	Offset      time.Duration
	AnchorAtEnd bool
}

// WindowOfSize constructs a window of a given size
func WindowOfSize(dt time.Duration) Window {
	return Window{
		Size:   dt,
		Offset: 0,
	}
}

// WithOffset returns an updated window with the offset set to a given value
func (w Window) WithOffset(dt time.Duration) Window {
	w.Offset = dt
	return w
}

// WithTimezoneOffset returns an updated window with the offset set to a value
// corresponding to a given timezone offset.
func (w Window) WithTimezoneOffset(dt time.Duration) Window {
	return w.WithOffset(-dt)
}

// WithAnchorAtEnd returns an updated window with the anchor location set to start (x=false) or end (x=true).
func (w Window) WithAnchorAtEnd(x bool) Window {
	w.AnchorAtEnd = x
	return w
}

// NextWindowStartAfter finds the next nearest point in time aligned to a dt-sized grid
func NextWindowStartAfter(t time.Time, w Window, inclusive bool) time.Time {
	tr := TruncUnix(t, w)
	if inclusive && tr.Equal(t) {
		return tr
	}
	return tr.Add(w.Size)
}

// PrevWindowStartBefore finds the previous nearest point in time aligned to a dt-sized grid
func PrevWindowStartBefore(t time.Time, w Window, inclusive bool) time.Time {
	tr := TruncUnix(t, w)
	if inclusive && tr.Equal(t) || tr.Before(t) {
		return tr
	}
	return tr.Add(-w.Size)
}

// TruncUnix returns the result of rounding t down to a multiple of window.Size (shifted by window.Offset).
// Can be used to calculate timezone-aware rounding.
// To do so, set the window's offset to the negated timezone's offset.
// For example, to perform correct truncation to day in a timezone with the offset 'UTC+03:00':
//
//	res := TruncUnix(t, WindowOfSize(24*time.Hour).WithOffset(-3*time.Hour))
//
// NB: this method of truncation SOMETIMES produces results different
// than the ones form t.Truncate(w.Size)
// It happends to odd window sizes (the ones a year is not divisble by).
// The reason is that this method starts counting time from the beginning of Unix era,
// but stdlib's Truncate() starts from year 1 or year 1985.
func TruncUnix(t time.Time, w Window) time.Time {
	return t.Add(time.Duration(
		-t.Add(-w.Offset).UnixNano() % int64(w.Size.Nanoseconds()),
	))
}
