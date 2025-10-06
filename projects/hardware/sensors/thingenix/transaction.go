package thingenix

import (
	"context"
	"io"

	"github.com/google/uuid"
	"github.com/pkg/errors"

	log "github.com/sirupsen/logrus"
	crc "urus.city/projects/hardware/common/checksums/crc16modbus"
)

// Transaction used to communicate with thingenix device by allowing device communications
// via simple ReadResponse and WriteRequest calls. It takes all the logic about siging requests with
// crc and checking data responses.
type Transaction interface {
	// ReadResponse reads response from device, check the data signature and crc.
	// Returnes only real response data without header and crc.
	ReadResponse(ctx context.Context, lenResponse int) ([]byte, error)
	// WriteRequest signs data request with crc and sends it to device.
	WriteRequest(ctx context.Context, request []byte) error
}

type transaction struct {
	l  *log.Entry
	tx io.ReadWriter
}

var _ Transaction = (*transaction)(nil)

func newTransaction(tx io.ReadWriter) Transaction {
	return &transaction{
		l:  log.WithField("transaction-id", uuid.New()),
		tx: tx,
	}
}

func (t *transaction) WriteRequest(ctx context.Context, request []byte) error {
	signedRequest, err := crc.SignBytesLE(request)
	if err != nil {
		return errors.Wrap(err, "failed to sign request")
	}

	t.l.Tracef("WriteRequest: %#v", signedRequest)

	_, err = t.tx.Write(signedRequest)
	return errors.Wrap(err, "write failed")
}

// ReadResponse reads response from a thingenix device.
// lenResponse is a length of response data without header and crc
func (t *transaction) ReadResponse(ctx context.Context, lenResponse int) ([]byte, error) {
	// Add 5 bytes to accommodate for header and crc
	lenResponse += 5
	response := make([]byte, lenResponse)

	bytesRead := 0

	for bytesRead < lenResponse {
		select {
		case <-ctx.Done():
			t.l.Errorf("ReadResponse: got %d bytes before cancel: %#v", bytesRead, response[:bytesRead])
			return nil, errors.Wrap(ctx.Err(), "read canceled by context")
		default:
			n, err := t.tx.Read(response[bytesRead:])
			if err != nil {
				return nil, errors.Wrap(err, "read failed")
			}
			bytesRead += n
		}
	}

	t.l.Tracef("ReadResponse: %#v", response)

	if response[0] != 0x4f {
		return nil, errors.New("unexpected result received: no preamble found")
	}

	if len(response) < minResponseLength {
		return nil, errors.New("response is too short")
	}

	err := crc.VerifyTrailingBytesLE(response)
	if err != nil {
		return nil, errors.Wrap(err, "crc checksum failed on device response")
	}

	// strip header and crc from response
	response = response[3 : len(response)-2]

	return response, nil
}
