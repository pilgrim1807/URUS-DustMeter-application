package types

import (
	"time"
)

// MapDate allows to convert time.Time to Date protobuf type
func MapDate(t time.Time) (*Date, error) {
	ts := t.UTC()

	return &Date{
		Year:  uint32(ts.Year()),
		Month: uint32(ts.Month()),
		Day:   uint32(ts.Day()),
	}, nil
}

// UnmapDate allows to convert protobuf Date value to time.Time
func UnmapDate(d *Date) (time.Time, error) {
	return time.Date(
		int(d.GetYear()),
		time.Month(d.GetMonth()),
		int(d.GetDay()),
		0, 0, 0, 0,
		time.UTC,
	), nil
}
