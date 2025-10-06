package mosreg

import (
	"encoding/json"
	"time"

	"urus.city/projects/hardware/locators"
	"urus.city/projects/hardware/senders/http/registry"
	"urus.city/projects/hardware/sensors"
)

func init() {
	registry.Register("mosreg_v1_json", newV1)
}

type v1 struct {
	JSONRPC string                 `json:"jsonrpc"`
	Method  string                 `json:"method"`
	Params  map[string]interface{} `json:"params"`
	ID      int                    `json:"id"`
}

func newV1(deviceID string, ts time.Time, _ *locators.LocationInfo, rds []sensors.Reading) ([]byte, error) {
	params := map[string]interface{}{}

	params["timestamp"] = ts
	params["id"] = deviceID

	for _, rd := range rds {
		params[rd.Name] = rd.Value
	}

	msg := v1{
		JSONRPC: "2.0",
		Method:  "IOT.DSDATA.INSERTDATA",
		Params:  params,
		ID:      1,
	}

	return json.Marshal(msg)
}
