package sensor

import (
	"context"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"urus.city/projects/hardware/common/adapters/serial"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/source"
)

func (s *sensorTestSuite) TestPoll() {
	s.port.On("Transaction").Return(s.rwm, nil).Once()

	s.rwm.On("Write", []byte("AT+CSQ\r\n")).Return(nil).Once()
	s.rwm.On("Read").Return(
		// Here's actual data response right from device
		[]byte("AT+CSQ\r\r\n+CSQ: 21,99\r\n\r\nOK\r\n"),
		nil,
	).Once()

	res, err := s.sensor.Poll(s.ctx)
	s.Require().NoError(err)
	s.Require().Equal(data.Values{
		ChannelRSSICSQ: 21,
		ChannelRSSIDBM: -71,
		// 0 <0.01%
		// 1 0.01% --- 0.1%
		// 2 0.1% --- 0.5%
		// 3 0.5% --- 1.0%
		// 4 1.0% --- 2.0%
		// 5 2.0% --- 4.0%
		// 6 4.0% --- 8.0%
		// 7 >=8.0%
		// 99 not known or not detectable
		ChannelBer: 99,
	}, res)
	s.Require().ElementsMatch(s.sensor.OutputChannels(), lo.Keys(res))
}

func (s *sensorTestSuite) TestErrorReceived() {
	s.port.On("Transaction").Return(s.rwm, nil).Once()

	s.rwm.On("Write", []byte("AT+CSQ\r\n")).Return(nil).Once()
	s.rwm.On("Read").Return(
		[]byte("AT+CSQ\r\r\n+CSQ: 21,99\r\n\r\nERROR\r\n"),
		nil,
	).Once()

	_, err := s.sensor.Poll(s.ctx)
	s.Require().Error(err)
	s.Require().Equal(`error received from AT compatible device: "AT+CSQ\r\r\n+CSQ: 21,99\r\n\r\nERROR"`, err.Error())
}

func (s *sensorTestSuite) TestResponseTimeout() {
	s.port.On("Transaction").Return(s.rwm, nil).Once()

	s.rwm.On("Write", []byte("AT+CSQ\r\n")).Return(nil).Once()
	s.rwm.On("Read").Run(func(args mock.Arguments) {
		time.Sleep(1200 * time.Millisecond)
	}).Return(
		[]byte(nil),
		nil,
	).Once()

	_, err := s.sensor.Poll(s.ctx)
	s.Require().EqualError(err, "failed to read AT+CSQ\r\n command response: context deadline exceeded")
}

// =================================
// Definitions
// =================================
type sensorTestSuite struct {
	suite.Suite

	ctx    context.Context
	port   *serial.Mock
	rwm    *serial.TransactionReadWriterMock
	sensor source.PollableSource
}

func (s *sensorTestSuite) SetupTest() {
	var err error

	s.ctx = context.Background()
	s.port = serial.NewMock()
	s.rwm = serial.NewTransactionReadWriterMock()
	s.sensor, err = New(s.port)
	s.Require().NoError(err)
}
func (s *sensorTestSuite) TearDownTest() {
	s.port.AssertExpectations(s.T())
	s.rwm.AssertExpectations(s.T())
}

func TestSensorTestSuite(t *testing.T) {
	suite.Run(t, &sensorTestSuite{})
}
