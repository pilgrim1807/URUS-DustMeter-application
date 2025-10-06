package sensor

import (
	"context"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"

	"urus.city/projects/hardware/common/adapters/at"
	"urus.city/projects/hardware/common/adapters/serial"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/engine/source"
)

var _ source.PollableSource = (*sensor)(nil)

type sensor struct {
	port serial.Serial
}

// New ...
func New(port serial.Serial) (source.PollableSource, error) {
	return &sensor{
		port: port,
	}, nil
}

func (s *sensor) Poll(ctx context.Context) (data.Values, error) {
	cmd := []byte("AT+CSQ\r\n")

	var resp []byte
	err := s.port.Transaction(ctx, func(tr io.ReadWriter) error {
		log.Tracef("Writing AT command: `%s` ...", cmd)
		n, err := tr.Write(cmd)
		if err != nil {
			return err
		}

		if n != len(cmd) {
			return errors.Errorf("inconsistent write of %s command", cmd)
		}

		ctx, cancel := context.WithTimeout(ctx, 1000*time.Millisecond)
		defer cancel()

		for len(resp) < 28 {
			// length of 28 is AT+CSQ echo + response in a form of `+CSQ: <rssi>,<ber>`
			// so the max message will fit 28 byte of data read

			select {
			case <-ctx.Done():
				return errors.Wrapf(ctx.Err(), "failed to read %s command response", cmd)
			default:
				buf := make([]byte, 64)
				log.Trace("awaiting for read completion ...")
				n, err := tr.Read(buf)
				if err != nil {
					return err
				}
				resp = append(resp, buf[:n]...)
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	log.Tracef("raw CSQ response read: %s", string(resp))

	response, err := at.ParseATResponse(cmd, resp)
	if err != nil {
		return nil, err
	}

	vv := strings.SplitN(response, ":", 2)
	if len(vv) != 2 {
		return nil, errors.Errorf("malformed AT command response: %s", response)
	}

	parts := strings.SplitN(strings.TrimSpace(vv[1]), ",", 2)
	if len(parts) != 2 {
		return nil, errors.Errorf("malformed AT command response (expected separator): %s", response)
	}

	rssi, err := strconv.ParseFloat(parts[0], 64)
	if err != nil {
		return nil, err
	}

	ber, err := strconv.ParseFloat(parts[1], 64)
	if err != nil {
		return nil, err
	}

	return data.Values{
		ChannelRSSICSQ: rssi,
		ChannelRSSIDBM: -113 + rssi*2,
		ChannelBer:     ber,
	}, nil
}

func (s *sensor) OutputChannels() []schema.Channel {
	return []schema.Channel{
		ChannelRSSICSQ,
		ChannelRSSIDBM,
		ChannelBer,
	}
}
