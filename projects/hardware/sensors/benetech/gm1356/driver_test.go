package gm1356

import (
	"context"
	"io"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

func TestAll(t *testing.T) {
	r := require.New(t)
	mockCtrl := gomock.NewController(t)

	devM := NewMockHIDRawDevice(mockCtrl)
	txM := NewMockReadWriter(mockCtrl)

	devM.EXPECT().
		Transaction(gomock.Any()).
		DoAndReturn(func(txFn func(rw io.ReadWriter) error) error {
			return txFn(txM)
		})

	txM.EXPECT().
		Write([]byte{
			// The data request.
			0x0,           // HID Report number. Device not using numbered report so it's set to 0 to use default output endpoint
			0xb3,          // This is the actual request code which asks device to send measured value.
			0x1, 0x2, 0x3, // This three bytes are just random number. Device won't respond if this set to fixed value and should be set at every request to different values.
			0x0, 0x0, 0x0, 0x0, // Just zero padding.
		}).
		Return(9, nil)
	txM.EXPECT().
		Read(gomock.Any()).
		DoAndReturn(func(buf []byte) (int, error) {
			copy(buf, []byte{
				// Device response.
				0x1, 0x49, // Current sound level in big endian. Divide this value by 10 and will get the DB value.
				0x40, 0x73, 0xc, 0xfe, 0x51, 0xff, // Device settings and some other shit we don't need to care about.
			})
			return 8, nil
		})

	rnd := byte(0)
	drv, err := newWithRnd(devM, func() byte {
		rnd++
		return rnd
	})
	r.NoError(err)

	res, err := drv.Poll(context.Background())
	r.NoError(err)
	r.Equal(data.Values{
		ChannelVolume: 32.9,
	}, res)

	r.Equal([]schema.Channel{
		"volume",
	}, drv.OutputChannels())
}
