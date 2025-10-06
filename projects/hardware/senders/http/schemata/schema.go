package schemata

import (
	"time"

	"urus.city/projects/hardware/locators"
	"urus.city/projects/hardware/sensors"
)

// Schema storage type for registry usage
type Schema map[string]SchemaConstructor

// SchemaConstructor is a function which returns marshaled data (the serialization type knowledge is on it's side)
// so you can call your schema like `name_json` or `name_xml` and get json or xml repectively depending on that name in
// []byte's returned
type SchemaConstructor func(deviceID string, ts time.Time, _ *locators.LocationInfo, rds []sensors.Reading) ([]byte, error)
