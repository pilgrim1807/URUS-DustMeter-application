package sink

import (
	"context"

	"urus.city/projects/hardware/blinker"
)

// Blinker is the blinker interface.
type Blinker[S blinker.Status[S]] interface {
	HandleNewStatus(context.Context, S) error
}
