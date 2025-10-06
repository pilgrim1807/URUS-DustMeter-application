package dialog

import (
	"bytes"
	"context"
	"io"
	"time"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/common/adapters/serial"
)

// Dialog ...
type Dialog interface {
	Send([]byte) Dialog
	Sleep(time.Duration) Dialog
	Expect([]byte) Dialog
	Do(context.Context) error
}

type dialog struct {
	port    serial.Serial
	actions []func(io.ReadWriter) error
}

// New ...
func New(sp serial.Serial) Dialog {
	return &dialog{
		port: sp,
	}
}

func (d *dialog) Send(buf []byte) Dialog {
	d.actions = append(d.actions, func(rw io.ReadWriter) error {
		_, err := rw.Write(buf)
		return err
	})
	return d
}

func (d *dialog) Expect(buf []byte) Dialog {
	d.actions = append(d.actions, func(rw io.ReadWriter) error {
		var data = make([]byte, len(buf))
		_, err := rw.Read(data)
		if err != nil {
			return err
		}

		if !bytes.Equal(buf, data) {
			return errors.Errorf("data missmatch: expected=`%v` vs actual=`%v`", buf, data)
		}
		return nil
	})
	return d
}

func (d *dialog) Sleep(st time.Duration) Dialog {
	d.actions = append(d.actions, func(rw io.ReadWriter) error {
		time.Sleep(st)
		return nil
	})
	return d
}

func (d *dialog) Do(ctx context.Context) error {
	return d.port.Transaction(ctx, func(rw io.ReadWriter) error {
		for _, fn := range d.actions {
			err := fn(rw)
			if err != nil {
				return err
			}
		}
		return nil
	})
}
