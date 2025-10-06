package thingenix

import (
	"context"
	"io"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/common/adapters/serial"
)

const minResponseLength = 5

// Sensor used to get data from thingenix sensors.
// It communicates with any serial device which uses common thningenix protocol
// by preparing and sending request data, receiving response and checking
// for valid answer. Then received data sent to data decoder converting it
// to a list of readings
type Sensor struct {
	port serial.Serial
}

// TransactionProcessor type used by functions returning raw request data
// for thingenix device
type TransactionProcessor func(ctx context.Context, tx Transaction) error

// New creates a new isntance of thingenix sensor
func New(port serial.Serial) *Sensor {
	return &Sensor{
		port: port,
	}
}

// RequestData sends data request, receives and decodes response returning
// list of decoded readings
func (s *Sensor) RequestData(ctx context.Context, proc TransactionProcessor) error {
	err := s.port.Transaction(ctx, func(rw io.ReadWriter) error {
		return proc(ctx, newTransaction(rw))
	})

	return errors.Wrap(err, "device transaction failed")
}
