package serial

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"

	log "github.com/sirupsen/logrus"
	"github.com/stretchr/testify/suite"
	"golang.org/x/sync/errgroup"
)

func (s *serialTestSuite) TestTransaction() {
	s.backendM.On("Write", []byte{0x1, 0x2}).Return(2, nil).Once()
	s.backendM.On("Read").Return([]byte{0x3, 0x4}, nil).Once()
	s.backendM.On("Close").Return(nil).Once()

	response := make([]byte, 2)
	err := s.sp.Transaction(s.ctx, func(rw io.ReadWriter) error {
		if _, err := rw.Write([]byte{0x1, 0x2}); err != nil {
			return err
		}

		if _, err := rw.Read(response); err != nil {
			return err
		}
		return nil
	})
	s.Require().NoError(err)
	s.Require().Equal([]byte{0x3, 0x4}, response)
}

func (s *serialTestSuite) TestTransactionSerialization() {
	eg, ctx := errgroup.WithContext(s.ctx)

	rec := &serialBackendRecorder{}

	sp, err := new(func(context.Context) (io.ReadWriteCloser, error) {
		return rec, nil
	}, Config{PortName: "test123"})
	s.Require().NoError(err)

	const N = 50

	for i := 0; i < N; i++ {
		eg.Go(func() error {
			response := make([]byte, 3)
			err := sp.Transaction(ctx, func(rw io.ReadWriter) error {
				if _, err := rw.Write([]byte{0x1, 0x2}); err != nil {
					return err
				}

				if _, err := rw.Read(response); err != nil {
					return err
				}
				return nil
			})

			s.Require().NoError(err)
			s.Require().Equal([]byte("abc"), response)

			return nil
		})
	}

	err = eg.Wait()
	s.Require().NoError(err)

	// we check that ops are always Write Read Close sequences
	// (one WRC sequence for each transaction)
	expRec := strings.Repeat("WRC", N)
	s.Require().Equal(expRec, rec.ops)
}

func (s *serialTestSuite) TestTransactionTimeout() {
	s.backendM.On("Close").Return(nil).Once()

	ctx, cancel := context.WithTimeout(s.ctx, 100*time.Millisecond)
	defer cancel()

	err := s.sp.Transaction(ctx, func(rw io.ReadWriter) error {
		time.Sleep(1 * time.Second)
		return nil
	})
	s.Require().Error(err)
	s.Require().Equal(
		"error awaiting operation completion: context deadline exceeded",
		err.Error(),
	)

	// Sleep to catch T2769 when goroutine send result to closed channel
	time.Sleep(2 * time.Second)
}

func (s *serialTestSuite) TestRead() {
	buf := make([]byte, 4)

	s.backendM.On("Read").Return([]byte{0x1, 0x2}, nil).Once()
	s.backendM.On("Close").Return(nil).Once()

	n, err := s.sp.Read(s.ctx, buf)
	s.Require().NoError(err)
	s.Require().Equal(2, n)
	s.Require().Equal([]byte{0x1, 0x2, 0x0, 0x0}, buf)
}

func (s *serialTestSuite) TestWrite() {
	s.backendM.On("Write", []byte{0x1, 0x2}).Return(2, nil).Once()
	s.backendM.On("Close").Return(nil).Once()

	n, err := s.sp.Write(s.ctx, []byte{0x1, 0x2})
	s.Require().NoError(err)
	s.Require().Equal(2, n)
}

// =================================
// Definitions
// =================================
type serialTestSuite struct {
	suite.Suite

	ctx      context.Context
	backendM *serialBackendMock
	sp       Serial
}

func (s *serialTestSuite) SetupTest() {
	log.SetLevel(log.DebugLevel)

	s.ctx = context.Background()
	s.backendM = newSerialBackendMock()

	var err error
	s.sp, err = new(func(context.Context) (io.ReadWriteCloser, error) {
		return s.backendM, nil
	}, Config{PortName: "test123"})
	s.Require().NoError(err)
}

func (s *serialTestSuite) TearDownTest() {
	s.backendM.AssertExpectations(s.T())
}

func TestSerialTestSuite(t *testing.T) {
	suite.Run(t, &serialTestSuite{})
}

var _ io.ReadWriteCloser = (*serialBackendMock)(nil)

type serialBackendRecorder struct {
	ops string
}

func newSerialBackendRecorder() *serialBackendRecorder {
	return &serialBackendRecorder{}
}

func (m *serialBackendRecorder) Read(p []byte) (int, error) {
	m.ops += "R"

	data := []byte("abc")

	copy(p, data)

	return len(data), nil
}

func (m *serialBackendRecorder) Write(p []byte) (n int, err error) {
	m.ops += "W"

	return len(p), nil
}

func (m *serialBackendRecorder) Close() error {
	m.ops += "C"

	return nil
}
