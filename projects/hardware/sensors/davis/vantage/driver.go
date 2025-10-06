package vantage

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"

	"urus.city/projects/hardware/common/adapters/serial"
	crc "urus.city/projects/hardware/common/checksums/crc16ccitt"
	"urus.city/projects/hardware/devices/filters"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/engine/source"
)

const loopResponseSize = 100

// Device response status codes
const (
	Acknowledge    ResponseCode = 0x06
	Cancel         ResponseCode = 0x18
	NotAcknowledge ResponseCode = 0x21
)

// ResponseCode is a device response status code
type ResponseCode byte

// String ...
func (r ResponseCode) String() string {
	descriptions := map[ResponseCode]string{
		0x06: "Acknowledge",
		0x18: "Cancel",
		0x21: "NotAcknowledge",
	}

	str, ok := descriptions[r]
	if !ok {
		return fmt.Sprintf("Unknown(%#x)", byte(r))
	}

	return str
}

// GetDataCmdFn ...
type GetDataCmdFn func() string

// LoopCommand returns command to request sensors data
// in LOOP format
func LoopCommand() string {
	return "LOOP 1\n"
}

// LPSCommand returns command to request sensors data
// in LOOP2 format
func LPSCommand() string {
	return "LPS 2 1\n"
}

type driver struct {
	port           serial.Serial
	getDataCommand GetDataCmdFn
	decoder        Decoder
	filter         filters.ValueFilter
}

// New creates a new driver instance
func New(port serial.Serial, decoder Decoder, getDataCmd GetDataCmdFn) (source.PollableSource, error) {
	filter, err := filters.NewThresholdFilter(filters.ThresholdFilterConfig{
		ChannelBarometer:              filters.ThresholdConfig{Min: 50000, Max: 120000},
		ChannelInsideTemp:             filters.ThresholdConfig{Min: -50, Max: 70},
		ChannelOutsideTemp:            filters.ThresholdConfig{Min: -50, Max: 70},
		ChannelInsideHumidity:         filters.ThresholdConfig{Min: 0, Max: 100},
		ChannelOutsideHumidity:        filters.ThresholdConfig{Min: 0, Max: 100},
		ChannelWindSpeed:              filters.ThresholdConfig{Min: 0, Max: 100},
		ChannelAvgWindSpeed10min:      filters.ThresholdConfig{Min: 0, Max: 100},
		ChannelAvgWindSpeed2min:       filters.ThresholdConfig{Min: 0, Max: 100},
		ChannelWindGust10min:          filters.ThresholdConfig{Min: 0, Max: 100},
		ChannelWindDirection:          filters.ThresholdConfig{Min: 0, Max: 360},
		ChannelWindGustDirection10min: filters.ThresholdConfig{Min: 0, Max: 360},
		ChannelRainRate:               filters.ThresholdConfig{Min: 0, Max: 10000},
	})
	if err != nil {
		return nil, errors.Wrap(err, "failed to initialize values filter")
	}

	return &driver{
		port:           port,
		getDataCommand: getDataCmd,
		decoder:        decoder,
		filter:         filter,
	}, nil
}

// Poll ...
func (d *driver) Poll(ctx context.Context) (data.Values, error) {
	var response []byte

	err := d.port.Transaction(ctx, func(rw io.ReadWriter) error {
		err := d.sendWakeUpSequence(ctx, rw)
		if err != nil {
			return errors.Wrap(err, "wakeup sequence failed")
		}

		_, err = rw.Write([]byte(d.getDataCommand()))
		if err != nil {
			return errors.Wrap(err, "data request failed")
		}

		response, err = d.readReponse(ctx, rw, loopResponseSize)
		if err != nil {
			return errors.Wrap(err, "failed to read response data")
		}

		code := ResponseCode(response[0])
		if code != Acknowledge {
			return errors.Errorf("invalid response code `%s`", code)
		}

		err = crc.VerifyTrailingBytesBE(response[1:])
		if err != nil {
			return errors.Wrap(err, "invalid crc checksum in device response")
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	data, err := d.decoder.Decode(response[1:])
	if err != nil {
		return nil, errors.Wrap(err, "failed to decode device response")
	}

	good, bad := d.filter.Process(data)
	if len(bad) > 0 {
		log.
			WithField("data", bad).
			Warn("dropping some data outside of the valid value range")
	}

	return good, nil
}

func (d *driver) readReponse(ctx context.Context, r io.Reader, len int) ([]byte, error) {
	response := make([]byte, len)
	bytesRead := 0

	ctx, cancel := context.WithTimeout(ctx, 1000*time.Millisecond)
	defer cancel()

	for bytesRead < len {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
			n, err := r.Read(response[bytesRead:])
			if err != nil {
				return nil, errors.Wrap(err, "read failed")
			}
			bytesRead += n
		}
	}

	return response, nil
}

func (d *driver) sendWakeUpSequence(ctx context.Context, rw io.ReadWriter) error {
	for i := 0; i < 3; i++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			_, err := rw.Write([]byte("\n"))
			if err != nil {
				return errors.Wrap(err, "failed to send data request")
			}

			timedContext, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
			defer cancel()

			response, err := d.readReponse(timedContext, rw, 2)
			if err != nil {
				// According to device documentation it may not
				// respond right away if it asleep. So we need
				// to try at least 3 times and only after that
				// consider that device failed
				if errors.Is(err, context.DeadlineExceeded) {
					continue
				}
				return err
			}

			if string(response) != "\n\r" {
				return errors.New("invalid response")
			}

			return nil
		}
	}

	return errors.New("no response from device")
}

// OutputChannels ...
func (d *driver) OutputChannels() []schema.Channel {
	return d.decoder.Channels()
}
