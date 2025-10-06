package sensors

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

type dummySensor struct{}

func (s *dummySensor) Read(context.Context) ([]Reading, error) {
	return nil, nil
}

func TestRegistry(t *testing.T) {
	r := require.New(t)

	r.NotPanics(func() {
		Register("dummy_sensor", func(json.RawMessage) (Sensor, error) {
			return &dummySensor{}, nil
		})
	})

	initFn, err := GetSensorByName("dummy_sensor")
	r.NoError(err)

	loc, err := initFn(nil)
	r.NoError(err)

	r.Equal(&dummySensor{}, loc.(*dummySensor))
}
