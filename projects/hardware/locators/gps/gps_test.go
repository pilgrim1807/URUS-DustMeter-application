package gps

import (
	"context"
	"testing"
	"time"

	"github.com/sirupsen/logrus"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/adapters/serial"
	"urus.city/projects/hardware/locators"
)

func init() {
	logrus.SetLevel(logrus.TraceLevel)
}

func TestLocatorGGANE(t *testing.T) {
	r := require.New(t)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	trwM := serial.NewTransactionReadWriterMock()
	defer trwM.AssertExpectations(t)

	portM := serial.NewMock()
	portM.AssertExpectations(t)

	portM.On("Transaction").Return(trwM, nil).Once()
	trwM.On("Read").Return([]byte("$GNGGA,190249.000,5550.8077,N,03739.3841,E,1,6,4.11,176.1,M,14.4,M,,*4A\r\n"), nil).Once()

	l, err := New(portM)
	r.NoError(err)

	loc, err := l.Locate(ctx)
	r.NoError(err)
	r.Equal(&locators.LocationInfo{
		Latitude:  55.84679500000001,
		Longitude: 37.65640166666667,
	}, loc)
}

func TestLocatorGGASW(t *testing.T) {
	r := require.New(t)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	trwM := serial.NewTransactionReadWriterMock()
	defer trwM.AssertExpectations(t)

	portM := serial.NewMock()
	portM.AssertExpectations(t)

	portM.On("Transaction").Return(trwM, nil).Once()
	trwM.On("Read").Return([]byte("$GNGGA,190249.000,5550.8077,S,03739.3841,W,1,6,4.11,176.1,M,14.4,M,,*45\r\n"), nil).Once()

	l, err := New(portM)
	r.NoError(err)

	loc, err := l.Locate(ctx)
	r.NoError(err)
	r.Equal(&locators.LocationInfo{
		Latitude:  -55.84679500000001,
		Longitude: -37.65640166666667,
	}, loc)
}

func TestLocatorRMCNE(t *testing.T) {
	r := require.New(t)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	trwM := serial.NewTransactionReadWriterMock()
	defer trwM.AssertExpectations(t)

	portM := serial.NewMock()
	portM.AssertExpectations(t)

	portM.On("Transaction").Return(trwM, nil).Once()
	trwM.On("Read").Return([]byte("$GNRMC,190249.000,A,5550.8077,N,03739.3841,E,0.00,249.91,190122,,,A*74\r\n"), nil).Once()

	l, err := New(portM)
	r.NoError(err)

	loc, err := l.Locate(ctx)
	r.NoError(err)
	r.Equal(&locators.LocationInfo{
		Latitude:  55.84679500000001,
		Longitude: 37.65640166666667,
	}, loc)
}

func TestLocatorRMCSW(t *testing.T) {
	r := require.New(t)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	trwM := serial.NewTransactionReadWriterMock()
	defer trwM.AssertExpectations(t)

	portM := serial.NewMock()
	portM.AssertExpectations(t)

	portM.On("Transaction").Return(trwM, nil).Once()
	trwM.On("Read").Return([]byte("$GNRMC,190249.000,A,5550.8077,S,03739.3841,W,0.00,249.91,190122,,,A*7B\r\n"), nil).Once()

	l, err := New(portM)
	r.NoError(err)

	loc, err := l.Locate(ctx)
	r.NoError(err)
	r.Equal(&locators.LocationInfo{
		Latitude:  -55.84679500000001,
		Longitude: -37.65640166666667,
	}, loc)
}

func TestLocatorRMCInStream(t *testing.T) {
	r := require.New(t)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	trwM := serial.NewTransactionReadWriterMock()
	defer trwM.AssertExpectations(t)

	portM := serial.NewMock()
	portM.AssertExpectations(t)

	portM.On("Transaction").Return(trwM, nil).Once()
	trwM.On("Read").Return([]byte("$GPGSV,3,1,11,29,63,103,,18,57,220,31,26,50,281,26,05,44,078,*7A\r\n"), nil).Once()
	trwM.On("Read").Return([]byte("$GNVTG,249.91,T,,M,0.00,N,0.00,K,A*24\r\n"), nil).Once()
	trwM.On("Read").Return([]byte("$GPGSA,A,3,25,18,23,16,26,,,,,,,,4.21,4.11,0.90*04\r\n"), nil).Once()
	trwM.On("Read").Return([]byte("$GLGSA,A,3,81,,,,,,,,,,,,4.21,4.11,0.90*1D\r\n"), nil).Once()
	trwM.On("Read").Return([]byte("$GNRMC,190249.000,A,5550.8077,S,03739.3841,W,0.00,249.91,190122,,,A*7B\r\n"), nil).Once()

	l, err := New(portM)
	r.NoError(err)

	loc, err := l.Locate(ctx)
	r.NoError(err)
	r.Equal(&locators.LocationInfo{
		Latitude:  -55.84679500000001,
		Longitude: -37.65640166666667,
	}, loc)
}
