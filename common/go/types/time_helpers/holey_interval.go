package time_helpers

import (
	"time"

	"github.com/google/go-intervals/timespanset"
)

type HoleyTimeInterval struct {
	tset *timespanset.Set
}

func EmptyHoleyTimeInterval() *HoleyTimeInterval {
	return &HoleyTimeInterval{
		tset: timespanset.Empty(),
	}
}

func NewHoleyTimeInterval(start, end time.Time) *HoleyTimeInterval {
	intvl := EmptyHoleyTimeInterval()
	intvl.InsertRightOpen(start, end)
	return intvl
}

type Timespan struct {
	Start time.Time
	End   time.Time
}

func NewTimespan(start, end time.Time) Timespan {
	return Timespan{start, end}
}

func HoleyTimeIntervalFromSpans(spans ...Timespan) *HoleyTimeInterval {
	hi := EmptyHoleyTimeInterval()
	for _, s := range spans {
		hi.InsertRightOpen(s.Start, s.End)
	}
	return hi
}

func (hi *HoleyTimeInterval) InsertRightOpen(start, end time.Time) {
	hi.tset.Insert(start, end)
}

func (hi *HoleyTimeInterval) Add(other *HoleyTimeInterval) {
	hi.tset.Add(other.tset)
}

func (hi *HoleyTimeInterval) Sub(other *HoleyTimeInterval) {
	hi.tset.Sub(other.tset)
}

func (hi *HoleyTimeInterval) Intersect(other *HoleyTimeInterval) {
	if other.IsEmpty() {
		return
	}
	hi.tset.Intersect(other.tset)
}

func (hi *HoleyTimeInterval) Extent() TimeInterval {
	start, end := hi.tset.Extent()
	return NewRightOpenInterval(start, end)
}

func (hi *HoleyTimeInterval) IsEmpty() bool {
	return hi.tset.Empty()
}

func (hi *HoleyTimeInterval) ToTimeIntervals() []TimeInterval {
	res := make([]TimeInterval, 0)
	s, e := hi.tset.Extent()
	hi.tset.IntervalsBetween(s, e, func(start, end time.Time) bool {
		res = append(res, NewRightOpenInterval(start, end))
		return true
	})
	return res
}

func (hi *HoleyTimeInterval) Clone() *HoleyTimeInterval {
	return &HoleyTimeInterval{
		tset: hi.tset.Copy(),
	}
}
