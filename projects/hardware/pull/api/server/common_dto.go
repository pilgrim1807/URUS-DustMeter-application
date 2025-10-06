package server

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"

	tsms "urus.city/projects/hardware/common/go/types/timestamp_ms"
	"urus.city/projects/hardware/kv/tsdb"
)

// RangeReadingsRequest is a set of query params used in range readings
// requests to specify the desired time interval.
// The resulting time interval has the shape `[From, To)`.
type RangeReadingsRequest struct {
	// From is an inclusive time bound (unix timestamp in seconds).
	// Must satisfy: `0 <= From < To`.
	From int64 `query:"from" json:"from"`
	// To is an exclusive time bound (unix timestamp in seconds).
	// Must satisfy: `From < To`.
	To int64 `query:"to" json:"to"`
}

// Validate ...
func (req RangeReadingsRequest) Validate() error {
	return validation.ValidateStruct(&req,
		validation.Field(&req.From, validation.Min(0), validation.Max(req.To).Exclusive()),
		validation.Field(&req.To, validation.Min(0), validation.Min(req.From).Exclusive()),
	)
}

func (req RangeReadingsRequest) toTimestampMSRange() tsdb.Range[tsms.TimestampMS] {
	return tsdb.NewRightOpenRange(
		tsms.FromUnixTimestamp(req.From),
		tsms.FromUnixTimestamp(req.To),
	)
}
