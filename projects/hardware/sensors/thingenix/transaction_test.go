package thingenix

import (
	"context"
	"testing"
	"time"

	"github.com/pkg/errors"
	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/adapters/serial"
)

func TestWriteRequest(t *testing.T) {
	r := require.New(t)
	ctx := context.Background()

	expReqData := []byte{0x4f, 0x02, 0x00, 0x41, 0x77}

	serialTxM := serial.NewTransactionReadWriterMock()
	defer serialTxM.AssertExpectations(t)

	// a-ok
	serialTxM.On("Write", expReqData).Return(nil).Once()

	tx := newTransaction(serialTxM)
	request := []byte{0x4f, 0x02, 0x00}

	err := tx.WriteRequest(ctx, request)
	r.NoError(err)

	// failure
	serialTxM.On("Write", expReqData).Return(errors.New("failure")).Once()

	tx = newTransaction(serialTxM)
	err = tx.WriteRequest(ctx, request)
	r.ErrorContains(err, "failure")
}

func TestReadResponse(t *testing.T) {
	r := require.New(t)
	ctx := context.Background()

	serialTxM := serial.NewTransactionReadWriterMock()
	defer serialTxM.AssertExpectations(t)

	// orbitrary device response. all we care about here is the first byte as a data marker
	// and last two bytes as a crc value
	response := []byte{0x4f, 0x02, 0x07, 0x0a, 0x00, 0x7d, 0x00, 0x00, 0xe6, 0x09, 0x56, 0x09}
	invalidResponse := []byte{0x4f, 0x02, 0x07, 0x0a, 0x00, 0x7d, 0x00, 0x00, 0xe6, 0x09, 0x00, 0x00}
	responseBodyLen := len(response) - 5 // Head + CRC

	// response in one go
	serialTxM.On("Read").Return(response, nil).Once()

	tx := newTransaction(serialTxM)
	data, err := tx.ReadResponse(ctx, responseBodyLen)
	r.NoError(err)
	r.Equal([]byte{0x0a, 0x00, 0x7d, 0x00, 0x00, 0xe6, 0x09}, data)

	// response in parts
	serialTxM.On("Read").Return(response[:5], nil).Once()
	serialTxM.On("Read").Return(response[5:], nil).Once()

	tx = newTransaction(serialTxM)
	data, err = tx.ReadResponse(ctx, responseBodyLen)
	r.NoError(err)
	r.Equal([]byte{0x0a, 0x00, 0x7d, 0x00, 0x00, 0xe6, 0x09}, data)

	// invalid crc
	serialTxM.On("Read").Return(invalidResponse, nil).Once()

	tx = newTransaction(serialTxM)
	_, err = tx.ReadResponse(ctx, responseBodyLen)
	r.ErrorContains(err, "CRC check failed")

	// read timeout
	ctx, cancel := context.WithTimeout(ctx, 10*time.Millisecond)
	defer cancel()

	serialTxM.On("Read").WaitUntil(time.After(20*time.Millisecond)).Return([]byte{}, nil).Once()

	tx = newTransaction(serialTxM)
	_, err = tx.ReadResponse(ctx, responseBodyLen)
	r.ErrorContains(err, "read canceled by context")
}
