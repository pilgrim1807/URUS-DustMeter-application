package gsm

import (
	"context"
	"io"
	"strings"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"
)

// SendATCommand send AT command to modem and returns response.
func SendATCommand(ctx context.Context, rw io.ReadWriter, command []byte, respLength int) ([]byte, error) {
	var resp []byte

	log.Tracef("writing AT command: `%s` ...", string(command))
	_, err := rw.Write([]byte(command))
	if err != nil {
		return nil, errors.Wrapf(err, "failed to write AT command %s", strings.TrimSpace(string(command)))
	}

	for len(resp) < respLength {
		select {
		case <-ctx.Done():
			return nil, errors.Wrapf(ctx.Err(), "context canceled while reading %s command response", strings.TrimSpace(string(command)))
		default:
			buf := make([]byte, 64)
			log.Trace("awaiting for read completion ...")
			n, err := rw.Read(buf)
			if err != nil {
				return nil, errors.Wrapf(err, "failed to read %s command response", strings.TrimSpace(string(command)))
			}
			resp = append(resp, buf[:n]...)
		}
	}

	return resp, nil
}
