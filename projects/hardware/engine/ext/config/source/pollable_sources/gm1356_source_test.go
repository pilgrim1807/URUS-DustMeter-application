package pollable_sources

import (
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"

	vtu "urus.city/projects/hardware/common/go/validationx/test_utils"
	"urus.city/projects/hardware/engine/config/parsed"
	"urus.city/projects/hardware/engine/source"
	"urus.city/projects/hardware/sensors/benetech/gm1356"
)

func TestGM1356SourceConfig(t *testing.T) {
	vtu.RunValidationTests(t, []vtu.TestCase{
		{
			Name: "a-ok",
			In: GM1356SourceConfig{
				Device: "/dev/hidraw0",
			},
		},
		{
			Name: "empty config",
			In:   GM1356SourceConfig{},
			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("device", "validation_required"),
		},
	})
}

func TestGM1356SourceFactoryFn(t *testing.T) {
	r := require.New(t)

	mockCtrl := gomock.NewController(t)
	devM := NewMockHIDRawDevice(mockCtrl)
	srcM := NewMockPollableSource(mockCtrl)

	ffn := NewGM1356SourceFactoryFn(
		func(devname string) gm1356.HIDRawDevice {
			r.Equal("/dev/hidraw0", devname)
			return devM
		},
		func(dev gm1356.HIDRawDevice) (source.PollableSource, error) {
			r.Equal(devM, dev)
			return srcM, nil
		})

	pSrc := ffn(GM1356SourceConfig{
		Device: "/dev/hidraw0",
	})
	r.NoError(pSrc.ParseError())

	src, err := pSrc.Build(parsed.U)
	r.NoError(err)
	r.Equal(srcM, src)
}
