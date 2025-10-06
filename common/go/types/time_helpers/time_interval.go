package time_helpers

import (
	"fmt"
	"time"
)

// TimeInterval ...
type TimeInterval struct {
	Start       time.Time `json:"start"`
	End         time.Time `json:"end"`
	IsLeftOpen  bool      `json:"is_left_open"`
	IsRightOpen bool      `json:"is_right_open"`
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

// NewEmptyInterval ...
func NewEmptyInterval() TimeInterval {
	return TimeInterval{
		IsLeftOpen:  true,
		IsRightOpen: true,
	}
}

// NewSinglePointInterval ...
func NewSinglePointInterval(t time.Time) TimeInterval {
	return TimeInterval{
		Start:       t,
		End:         t,
		IsLeftOpen:  false,
		IsRightOpen: false,
	}
}

// NewClosedInterval ...
func NewClosedInterval(start, end time.Time) TimeInterval {
	return TimeInterval{
		Start:       start,
		End:         end,
		IsLeftOpen:  false,
		IsRightOpen: false,
	}
}

// NewOpenInterval ...
func NewOpenInterval(start, end time.Time) TimeInterval {
	return TimeInterval{
		Start:       start,
		End:         end,
		IsLeftOpen:  true,
		IsRightOpen: true,
	}
}

// NewRightOpenInterval ...
func NewRightOpenInterval(start, end time.Time) TimeInterval {
	return TimeInterval{
		Start:       start,
		End:         end,
		IsLeftOpen:  false,
		IsRightOpen: true,
	}
}

// NewLeftOpenInterval ...
func NewLeftOpenInterval(start, end time.Time) TimeInterval {
	return TimeInterval{
		Start:       start,
		End:         end,
		IsLeftOpen:  true,
		IsRightOpen: false,
	}
}

func (ti TimeInterval) String() string {
	return fmt.Sprintf(
		"TimeInterval: %s%v, %v%s",
		parens[pidx{"left", ti.IsLeftOpen}],
		ti.Start,
		ti.End,
		parens[pidx{"right", ti.IsRightOpen}],
	)
}

// Includes checks if a given t belongs to the interval
func (ti TimeInterval) Includes(t time.Time) bool {
	if ti.IsEmpty() {
		return false
	}

	switch {
	case ti.IsLeftOpen && ti.IsRightOpen:
		return t.After(ti.Start) && t.Before(ti.End)
	case ti.IsLeftOpen && !ti.IsRightOpen:
		return t.After(ti.Start) && (t.Before(ti.End) || t.Equal(ti.End))
	case !ti.IsLeftOpen && ti.IsRightOpen:
		return (t.After(ti.Start) || t.Equal(ti.Start)) && t.Before(ti.End)
	case !ti.IsLeftOpen && !ti.IsRightOpen:
		return (t.After(ti.Start) || t.Equal(ti.Start)) && (t.Before(ti.End) || t.Equal(ti.End))
	}

	return false
}

// AlignedTo aligns interval's end to a time grid of a given size dt
// Each end either stays unchanged or moves forward in time.
func (ti TimeInterval) AlignedTo(w Window) TimeInterval {
	if !w.AnchorAtEnd {
		return NewRightOpenInterval(
			NextWindowStartAfter(ti.Start, w, !ti.IsLeftOpen),
			NextWindowStartAfter(ti.End, w, ti.IsRightOpen),
		)
	}

	return NewRightOpenInterval(
		NextWindowStartAfter(ti.Start.Add(-w.Size), w, !ti.IsLeftOpen),
		NextWindowStartAfter(ti.End.Add(-w.Size), w, ti.IsRightOpen),
	)
}

// WindowsSpan calculates a set of time windows of a given size
// which intersect the interval, and returns starting points of those windows.
func (ti TimeInterval) WindowsSpan(w Window) []time.Time {
	fr := TruncUnix(ti.Start, w)
	res := make([]time.Time, 0)
	for fr.Before(ti.End) || (fr.Equal(ti.End) && !ti.IsRightOpen) {
		res = append(res, fr)
		fr = fr.Add(w.Size)
	}

	return res
}

// TrimAfter cuts off the tail of the interval after (including) a given time t
func (ti TimeInterval) TrimAfter(t time.Time) TimeInterval {
	if t.Before(ti.Start) || t.Equal(ti.Start) {
		return NewEmptyInterval()
	}

	if t.After(ti.End) {
		return ti
	}

	return TimeInterval{
		Start:       ti.Start,
		End:         t,
		IsLeftOpen:  ti.IsLeftOpen,
		IsRightOpen: true,
	}
}

// PartsRelativeTo returns parts of the interval which are to the left and to the right of the given point
// NB: the point t itself is considered to be belonging to the right part
func (ti TimeInterval) PartsRelativeTo(t time.Time) (TimeInterval, TimeInterval) {
	if ti.IsEmpty() {
		return NewEmptyInterval(), NewEmptyInterval()
	}

	if ti.Includes(t) {
		return TimeInterval{
				Start:       ti.Start,
				IsLeftOpen:  ti.IsLeftOpen,
				End:         t,
				IsRightOpen: true,
			}.NormalizeEmpty(),
			TimeInterval{
				Start:       t,
				IsLeftOpen:  false,
				End:         ti.End,
				IsRightOpen: ti.IsRightOpen,
			}.NormalizeEmpty()
	}

	if ti.End.Before(t) || ti.End.Equal(t) {
		return ti, NewEmptyInterval()
	}

	return NewEmptyInterval(), ti
}

// SplitIntoMaxDurationChunks splits the interval into adjacent parts size of which is limited by 'sz'.
// Some parts can be shorted then 'sz'.
func (ti TimeInterval) SplitIntoMaxDurationChunks(sz time.Duration) []TimeInterval {
	res := []TimeInterval{}

	curStart := ti.Start
	curStartIsOpen := ti.IsLeftOpen

	for sp := ti.Start.Add(sz); sp.Before(ti.End); sp = sp.Add(sz) {
		rTi := TimeInterval{
			Start:       curStart,
			IsLeftOpen:  curStartIsOpen,
			End:         sp,
			IsRightOpen: true,
		}

		res = append(res, rTi)

		curStart = sp
		curStartIsOpen = false
	}

	res = append(res, TimeInterval{
		Start:       curStart,
		IsLeftOpen:  curStartIsOpen,
		End:         ti.End,
		IsRightOpen: ti.IsRightOpen,
	})

	return res
}

// IsEmpty ...
// TODO: it doesn't seem to be the precise definition of emptiness,
// but it needs some additional thinking to get it right and not break existing users of this
// (in particular, it's used through NormalizeEmpty())
func (ti TimeInterval) IsEmpty() bool {
	return ti.Start.Equal(ti.End) && (ti.IsRightOpen || ti.IsLeftOpen)
}

// IsUnix checks that both ends have unix timestamp >= 0
func (ti TimeInterval) IsUnix() bool {
	return ti.Start.Unix() >= 0 && ti.End.Unix() >= 0
}

// Equal checks the this interval is "equal" to the other
// TODO: some possible edgecases are omitted (like: are two "empty" intervals equal?)
func (ti TimeInterval) Equal(other TimeInterval) bool {
	return true &&
		ti.Start.Equal(other.Start) &&
		ti.End.Equal(other.End) &&
		ti.IsLeftOpen == other.IsLeftOpen &&
		ti.IsRightOpen == other.IsRightOpen
}

// NormalizeEmpty ...
func (ti TimeInterval) NormalizeEmpty() TimeInterval {
	if ti.IsEmpty() {
		return NewEmptyInterval()
	}

	return ti
}

// ApproxDuration returns the `end-start` of a TimeInterval, ignoring
// the type of bounds. If the duration is negative it returns 0.
func (ti TimeInterval) ApproxDuration() time.Duration {
	d := ti.End.Sub(ti.Start)

	if d < 0 {
		return 0
	}

	return d
}
