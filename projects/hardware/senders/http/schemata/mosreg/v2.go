package mosreg

import (
	"encoding/json"
	"time"

	"urus.city/projects/hardware/locators"
	"urus.city/projects/hardware/senders/http/registry"
	"urus.city/projects/hardware/sensors"
)

func init() {
	registry.Register("mosreg_v2_json", newV2)
}

type v2 struct {
	ID        string             `json:"id"`
	Timestamp time.Time          `json:"timestamp"`
	Items     map[string]float64 `json:"items"`
}

func newV2(deviceID string, ts time.Time, _ *locators.LocationInfo, rds []sensors.Reading) ([]byte, error) {
	items := make(map[string]float64)

	for _, rd := range rds {
		items[rd.Name] = rd.Value
	}

	msg := v2{
		ID:        deviceID,
		Timestamp: ts,
		Items:     items,
	}

	return json.Marshal(msg)
}
