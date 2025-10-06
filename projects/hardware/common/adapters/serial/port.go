package serial

import (
	"context"
	"io"
	"time"

	"github.com/pkg/errors"
	sp "go.bug.st/serial"
)

func newPortOpener(cfg Config) func(context.Context) (io.ReadWriteCloser, error) {
	return func(ctx context.Context) (io.ReadWriteCloser, error) {
		pm, err := mkParityMode(cfg.ParityMode)
		if err != nil {
			return nil, err
		}

		sb, err := mkStopBits(cfg.StopBits)
		if err != nil {
			return nil, err
		}

		port, err := sp.Open(cfg.PortName, &sp.Mode{
			BaudRate: int(cfg.BaudRate),
			Parity:   pm,
			DataBits: int(cfg.DataBits),
			StopBits: sb,
		})
		if err != nil {
			return nil, err
		}

		err = port.SetReadTimeout(mkReadTimeout(ctx, cfg.ReadTimeout))
		if err != nil {
			return nil, err
		}

		return port, nil
	}
}

func mkParityMode(pm ParityMode) (sp.Parity, error) {
	switch pm {
	case ParityModeEven:
		return sp.EvenParity, nil
	case ParityModeNone:
		return sp.NoParity, nil
	case ParityModeOdd:
		return sp.OddParity, nil
	default:
		return sp.NoParity, errors.Errorf("unexpected parity mode: %s", pm)
	}
}

func mkStopBits(sb StopBits) (sp.StopBits, error) {
	switch sb {
	case StopBits1:
		return sp.OneStopBit, nil
	default:
		return sp.OneStopBit, errors.Errorf("unexpected stop bits: %v", sb)
	}
}

func mkReadTimeout(ctx context.Context, timeout time.Duration) time.Duration {
	if timeout > 0 {
		return timeout
	}

	if dl, ok := ctx.Deadline(); ok {
		return time.Until(dl)
	}

	return sp.NoTimeout
}
