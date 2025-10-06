package mosreg

import (
	"encoding/json"
	"time"

	cmodels "urus.city/projects/ecomon2/common/models"
	"urus.city/projects/hardware/locators"
	"urus.city/projects/hardware/senders/http/registry"
	"urus.city/projects/hardware/sensors"
)

func init() {
	registry.Register("thingenix", newThingenix)
}

type v2 struct {
	ID        string             `json:"_id"`
	Context   string             `json:"context"`
	Timestamp time.Time          `json:"timestamp"`
	Location  cmodels.LatLong    `json:"loc"`
	Items     map[string]float64 `json:"items"`
}

func newThingenix(deviceID string, ts time.Time, li *locators.LocationInfo, rds []sensors.Reading) ([]byte, error) {
	items := make(map[string]float64)

	for _, rd := range rds {
		items[rd.Name] = rd.Value
	}

	msg := v2{
		ID:        deviceID,
		Context:   deviceID,
		Timestamp: ts,
		Location: cmodels.LatLong{
			Lat:  li.Latitude,
			Long: li.Longitude,
		},
		Items: items,
	}

	return json.Marshal(msg)
}
