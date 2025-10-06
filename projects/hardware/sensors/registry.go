package sensors

import (
	"encoding/json"
	"sync"

	"github.com/pkg/errors"
)

var (
	registry = make(map[string]func(cfg json.RawMessage) (Sensor, error))
	mutex    sync.Mutex
)

// Register ...
func Register(name string, constructor func(cfg json.RawMessage) (Sensor, error)) {
	mutex.Lock()
	defer mutex.Unlock()

	registry[name] = constructor
}

// GetSensorByName ...
func GetSensorByName(name string) (func(cfg json.RawMessage) (Sensor, error), error) {
	mutex.Lock()
	defer mutex.Unlock()

	initFn, ok := registry[name]
	if !ok {
		return nil, errors.Errorf("sensor not found: `%s`", name)
	}
	return initFn, nil
}

// ListRegisteredSensors ...
func ListRegisteredSensors() (ss []string) {
	mutex.Lock()
	defer mutex.Unlock()

	for sensorName := range registry {
		ss = append(ss, sensorName)
	}
	return
}
