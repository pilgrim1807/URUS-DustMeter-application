package modbus

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"urus.city/projects/hardware/common/adapters/serial"
)

func TestReadInputRegisters(t *testing.T) {
	type testCase struct {
		name    string
		resp    []byte
		expResp []byte
		expErr  error
	}

	tcs := []testCase{
		{
			name: "successful request",
			resp: []byte{
				0x1,                    // ServerID
				0x4,                    // ReadInputRegisters command code
				0x04,                   // 4 bytes of data
				0x01, 0x00, 0x02, 0x00, // registers data
				0xfb, 0x18, // crc
			},
			expResp: []byte{
				0x01, 0x00, 0x02, 0x00, // registers data
			},
		},
		{
			name: "invalid crc",
			resp: []byte{
				0x1,                    // ServerID
				0x4,                    // ReadInputRegisters command code
				0x04,                   // 4 bytes of data
				0x01, 0x00, 0x02, 0x00, // registers data
				0x00, 00, // crc
			},
			expErr: errors.New("invalid crc"),
		},
		{
			name:    "context timeout",
			expResp: []byte(nil),
			expErr:  context.DeadlineExceeded,
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			expReq := []byte{
				0x1,      // ServerID
				0x4,      // ReadInputRegisters command code
				0x0, 0xA, // start register
				0x0, 0x2, // how many registers to read
				0x51, 0xc9, // crc
			}

			portM := serial.NewMock()
			defer portM.AssertExpectations(t)

			transM := serial.NewTransactionReadWriterMock()
			defer portM.AssertExpectations(t)

			portM.On("Transaction").Return(transM, nil).Once()
			transM.On("Write", expReq).Return(nil).Once()
			transM.On("Read").Return(tc.resp, nil)

			mb := NewRTUClient(portM)

			ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
			defer cancel()

			resp, err := mb.ReadInputRegisters(ctx, 1, 10, 2)
			if tc.expErr == nil {
				r.NoError(err)
				r.Equal(tc.expResp, resp)
			} else {
				r.ErrorContains(err, tc.expErr.Error())
			}
		})
	}
}
