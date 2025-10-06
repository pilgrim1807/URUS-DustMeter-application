package gm1356

import (
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"math/rand"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/engine/source"
)

type driver struct {
	device HIDRawDevice
	rnd    func() byte
}

var _ source.PollableSource = (*driver)(nil)

// New ...
func New(device HIDRawDevice) (source.PollableSource, error) {
	return newWithRnd(device, rnd)
}

func newWithRnd(device HIDRawDevice, rnd func() byte) (source.PollableSource, error) {
	return &driver{
		device: device,
		rnd:    rnd,
	}, nil
}

// OutputChannels ...
func (drv *driver) OutputChannels() []schema.Channel {
	return []schema.Channel{
		ChannelVolume,
	}
}

// Poll ...
func (drv *driver) Poll(ctx context.Context) (data.Values, error) {
	var res data.Values

	err := drv.device.Transaction(func(rw io.ReadWriter) error {
		report := []byte{0x00, 0xb3, drv.rnd(), drv.rnd(), drv.rnd(), 0x00, 0x00, 0x00, 0x00}
		_, err := rw.Write(report)
		if err != nil {
			return errors.Wrap(err, "write report")
		}

		buf := make([]byte, 8)
		n, err := rw.Read(buf)
		if err != nil {
			return errors.Wrap(err, "read report")
		}

		if n != 8 {
			return errors.Errorf("invalid report size of %d bytes while expecting 8 bytes.", n)
		}

		var val int16
		err = binary.Read(bytes.NewBuffer(buf), binary.BigEndian, &val)
		if err != nil {
			return errors.Wrap(err, "read value")
		}

		res = data.Values{
			ChannelVolume: float64(val) / 10,
		}

		return nil
	})

	return res, err
}

func rnd() byte {
	return byte(rand.Intn(255))
}
