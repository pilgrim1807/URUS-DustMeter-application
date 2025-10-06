package senders

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"urus.city/projects/hardware/locators"
	"urus.city/projects/hardware/sensors"
)

type dummySender struct{}

func (s *dummySender) Send(context.Context, time.Time, *locators.LocationInfo, []sensors.Reading) error {
	return nil
}

func TestRegistry(t *testing.T) {
	r := require.New(t)

	r.NotPanics(func() {
		Register("dummy_sender", func(json.RawMessage) (Sender, error) {
			return &dummySender{}, nil
		})
	})

	initFn, err := GetSenderByName("dummy_sender")
	r.NoError(err)

	sndr, err := initFn(nil)
	r.NoError(err)

	r.Equal(&dummySender{}, sndr.(*dummySender))
}
