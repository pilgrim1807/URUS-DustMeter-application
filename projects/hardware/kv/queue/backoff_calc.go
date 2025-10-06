package queue

import (
	"math"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/samber/lo"
)

// BackoffCalc is used to calculate backoff duration based on some initial
// settings and an attempt number.
type BackoffCalc struct {
	InitialBackoff        time.Duration
	NextBackoffMultiplier float64
	MaxBackoff            time.Duration
}

// Validate ...
func (c BackoffCalc) Validate() error {
	return validation.ValidateStruct(
		&c,
		validation.Field(
			&c.InitialBackoff,
			validation.Required,
			validation.Min(0).Exclusive(),
		),
		validation.Field(
			&c.NextBackoffMultiplier,
			validation.Required,
			validation.Min(1.0),
		),
		validation.Field(
			&c.MaxBackoff,
			validation.Required,
			validation.Min(0).Exclusive(),
		),
	)
}

// BackoffDuration calculates backoff duration for an attempt with a given
// numebr.
func (c *BackoffCalc) BackoffDuration(attempt int) time.Duration {
	if attempt <= 0 {
		return 0
	}

	curMultiplier := math.Pow(c.NextBackoffMultiplier, float64(attempt-1))
	toSleepNS := curMultiplier * float64(c.InitialBackoff.Nanoseconds())

	// check for overflows
	if toSleepNS > float64(math.MaxInt64) {
		return c.MaxBackoff
	}

	return lo.Min([]time.Duration{
		time.Duration(toSleepNS) * time.Nanosecond,
		c.MaxBackoff,
	})
}
