package api

import (
	"encoding/json"

	"urus.city/projects/hardware/kv/tsdb"
)

// TSSerializer is the interface the JSON API server uses to generate responses
// for time series data range requests.
type TSSerializer[T any] interface {
	SerializeJSON([]tsdb.Reading[T]) (json.RawMessage, error)
}
