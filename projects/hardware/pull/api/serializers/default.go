package serializers

import (
	"encoding/json"

	"urus.city/projects/hardware/kv/tsdb"
	"urus.city/projects/hardware/pull/api"
)

// DefaultSerializer serializes a slice of float64 readings into JSON with the
// following structure:
//
//	{
//	  "readings": [
//	    [1676698725000, 147.3],
//	    [1676698726123, 10.0],
//	    ...
//	  ]
//	}
type DefaultSerializer struct{}

var _ api.TSSerializer[float64] = (*DefaultSerializer)(nil)

// SerializeJSON implements `api.TSSerializer`.
func (*DefaultSerializer) SerializeJSON(rs []tsdb.Reading[float64]) (json.RawMessage, error) {
	// the reading DTO is a pair [timestamp_ms, value]
	// the same one is used in our public API in the cloud/onprem
	type reading = [2]float64

	rsDTO := make([]reading, len(rs))
	for i, r := range rs {
		rsDTO[i] = reading{float64(r.TimestampMS), r.Value}
	}

	return json.Marshal(struct {
		Readings []reading `json:"readings"`
	}{rsDTO})
}
