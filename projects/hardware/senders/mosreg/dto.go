package mosreg

import (
	"encoding/json"
	"time"

	"github.com/pkg/errors"
	"urus.city/projects/hardware/sensors"
)

type mosregMessageV1 struct {
	JSONRPC string                 `json:"jsonrpc"`
	Method  string                 `json:"method"`
	Params  map[string]interface{} `json:"params"`
	ID      int                    `json:"id"`
}

func newMosregMessageV1(deviceID string, ts time.Time, rds []sensors.Reading) ([]byte, error) {
	params := map[string]interface{}{}

	params["timestamp"] = ts
	params["id"] = deviceID

	for _, rd := range rds {
		params[rd.Name] = rd.Value
	}

	msg := mosregMessageV1{
		JSONRPC: "2.0",
		Method:  "IOT.DSDATA.INSERTDATA",
		Params:  params,
		ID:      1,
	}

	return json.Marshal(msg)
}

type mosregMessageV2 struct {
	ID        string             `json:"id"`
	Timestamp time.Time          `json:"timestamp"`
	Items     map[string]float64 `json:"items"`
}

func newMosregMessageV2(deviceID string, ts time.Time, rds []sensors.Reading) ([]byte, error) {
	items := make(map[string]float64)

	for _, rd := range rds {
		items[rd.Name] = rd.Value
	}

	msg := mosregMessageV2{
		ID:        deviceID,
		Timestamp: ts,
		Items:     items,
	}

	return json.Marshal(msg)
}

func newMessage(schema, deviceID string, ts time.Time, rds []sensors.Reading) ([]byte, error) {
	switch schema {
	case "v1":
		return newMosregMessageV1(deviceID, ts, rds)
	case "v2":
		return newMosregMessageV2(deviceID, ts, rds)
	default:
		return nil, errors.Errorf("unexpected schema: %s", schema)
	}
}
