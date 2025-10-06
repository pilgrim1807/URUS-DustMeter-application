package dialog

import (
	"context"
	"testing"
	"time"

	"github.com/pkg/errors"
	"github.com/stretchr/testify/suite"

	"urus.city/projects/hardware/common/adapters/serial"
)

func (s *dialogTestSuite) TestDialog() {
	s.transactionM.On("Write", []byte("AT")).Return(nil).Once()
	s.transactionM.On("Read").Return([]byte("AT\r\nOK\r\n"), nil).Once()
	s.transactionM.On("Write", []byte("AT+CGDCONT")).Return(nil).Once()
	s.transactionM.On("Read").Return([]byte(`AT+CGDCONT=1,"IP","apn.isp.com"\r\nOK\r\n`), nil).Once()

	err := New(s.serialM).
		Send([]byte("AT")).
		Expect([]byte("AT\r\nOK\r\n")).
		Sleep(500 * time.Millisecond).
		Send([]byte("AT+CGDCONT")).
		Expect([]byte(`AT+CGDCONT=1,"IP","apn.isp.com"\r\nOK\r\n`)).
		Do(s.ctx)
	s.Require().NoError(err)
}

func (s *dialogTestSuite) TestExpectationMissmatch() {
	s.transactionM.On("Write", []byte("AT")).Return(nil).Once()
	s.transactionM.On("Read").Return([]byte("AT\r\nOKOKOK\r\n"), nil).Once()

	err := New(s.serialM).
		Send([]byte("AT")).
		Expect([]byte("AT\r\nOK\r\n")).
		Do(s.ctx)
	s.Require().Error(err)
	s.Require().Equal(
		"data missmatch: expected=`[65 84 13 10 79 75 13 10]` vs actual=`[65 84 13 10 79 75 79 75]`",
		err.Error(),
	)
}

func (s *dialogTestSuite) TestErrorsWithinDialog() {
	s.transactionM.On("Write", []byte("AT")).Return(nil).Once()
	s.transactionM.On("Read").Return([]byte("AT\r\nOK\r\n"), errors.New("blah")).Once()

	err := New(s.serialM).
		Send([]byte("AT")).
		Expect([]byte("AT\r\nOK\r\n")).
		Do(s.ctx)
	s.Require().Error(err)
	s.Require().Equal("blah", err.Error())
}

// =================================
// Definitions
// =================================
type dialogTestSuite struct {
	suite.Suite

	ctx          context.Context
	serialM      *serial.Mock
	transactionM *serial.TransactionReadWriterMock
}

func (s *dialogTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.serialM = serial.NewMock()
	s.transactionM = serial.NewTransactionReadWriterMock()

	s.serialM.On("Transaction").Return(s.transactionM, nil).Once()
}

func (s *dialogTestSuite) TearDownTest() {
	s.serialM.AssertExpectations(s.T())
	s.transactionM.AssertExpectations(s.T())
}

func TestDialogTestSuite(t *testing.T) {
	suite.Run(t, &dialogTestSuite{})
}
