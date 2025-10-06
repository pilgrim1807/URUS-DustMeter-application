package pollable_sources

import (
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"

	vtu "urus.city/projects/hardware/common/go/validationx/test_utils"
	"urus.city/projects/hardware/engine/config/parsed"
)

func TestDeviceProxyConfig(t *testing.T) {
	vtu.RunValidationTests(t, []vtu.TestCase{
		{
			Name: "a-ok",
			In: ProxyDeviceConfig{
				DeviceName: "test",
			},
		},
		{
			Name: "empty config",
			In:   ProxyDeviceConfig{},
			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("device_name", "validation_required"),
		},
	})
}

func TestNewDeviceProxySourceFactoryFn(t *testing.T) {
	r := require.New(t)
	mockCtrl := gomock.NewController(t)

	providerM := NewMockDeviceProxySourceProvider(mockCtrl)
	srcM := NewMockPollableSource(mockCtrl)

	providerM.EXPECT().
		NewSource("test_dev").
		Return(srcM, nil).
		Times(1)

	factFn := NewDeviceProxySourceFactoryFn(providerM)
	pSrc := factFn(ProxyDeviceConfig{
		DeviceName: "test_dev",
	})
	r.NoError(pSrc.ParseError())

	src, err := pSrc.Build(parsed.U)
	r.NoError(err)
	r.Equal(srcM, src)
}
