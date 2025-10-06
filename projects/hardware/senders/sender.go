package senders

import (
	"context"
	"time"

	"urus.city/projects/hardware/locators"
	"urus.city/projects/hardware/sensors"
)

// Sender ...
type Sender interface {
	Send(ctx context.Context, ts time.Time, li *locators.LocationInfo, rds []sensors.Reading) error
}
