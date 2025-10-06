package serial

import (
	"context"
	"io"
	"sync"

	"github.com/google/uuid"
	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"
)

var _ Serial = (*serial)(nil)

type (
	// TransactionFunc ...
	TransactionFunc func(io.ReadWriter) error

	portOpenerFunc func(context.Context) (io.ReadWriteCloser, error)
)

// ReadWriterWithContext ...
type ReadWriterWithContext interface {
	Read(context.Context, []byte) (int, error)
	Write(context.Context, []byte) (int, error)
}

// Serial ...
type Serial interface {
	ReadWriterWithContext
	Transaction(context.Context, TransactionFunc) error
}

type serial struct {
	portOpener portOpenerFunc
	lock       *sync.Mutex
	log        *log.Entry
}

// New ...
func New(cfg Config) (Serial, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return new(newPortOpener(cfg), cfg)
}

func new(portOpener portOpenerFunc, cfg Config) (Serial, error) {
	return &serial{
		portOpener: portOpener,
		lock:       &sync.Mutex{},
		log: log.WithFields(log.Fields{
			"component": "serial",
			"port":      cfg.PortName,
		}),
	}, nil
}

func (s *serial) Read(ctx context.Context, buf []byte) (int, error) {
	var n int
	return n, s.Transaction(ctx, func(rw io.ReadWriter) (err error) {
		n, err = rw.Read(buf)
		return err
	})
}

func (s *serial) Write(ctx context.Context, buf []byte) (int, error) {
	var n int
	return n, s.Transaction(ctx, func(rw io.ReadWriter) (err error) {
		n, err = rw.Write(buf)
		return err
	})
}

func (s *serial) Transaction(ctx context.Context, fn TransactionFunc) error {
	log := s.log.WithField("transaction-id", uuid.New())

	log.Debugf("transaction is starting")

	defer func() {
		log.Debugf("transaction is done")
	}()

	if !s.lock.TryLock() {
		log.Debugf("port is busy, waiting...")
		s.lock.Lock()
	}
	defer s.lock.Unlock()

	port, err := s.portOpener(ctx)
	if err != nil {
		return errors.Wrapf(err, "opener")
	}

	c := make(chan error, 1)

	go func() {
		log.Debugf("starting transaction goroutine")
		c <- fn(port)
	}()

	select {
	case err := <-c:
		closeErr := port.Close()
		if closeErr != nil {
			log.WithError(closeErr).Errorf("close port")
		}

		return errors.Wrap(err, "backend operation error")
	case <-ctx.Done():
		closeErr := port.Close()
		if closeErr != nil {
			log.WithError(closeErr).Errorf("close port")
		}

		// make sure the goroutine has exited
		log.Debugf("waiting for transaction goroutine to exit")
		<-c

		return errors.Wrap(ctx.Err(), "error awaiting operation completion")
	}
}
