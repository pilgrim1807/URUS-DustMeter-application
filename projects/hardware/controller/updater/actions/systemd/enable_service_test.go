package systemd

import (
	"context"
	"testing"

	"github.com/coreos/go-systemd/v22/dbus"
	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/go/types/paramsmap"
	"urus.city/projects/ecomon2/common/systemd"
)

func TestEnableServiceAll(t *testing.T) {
	r := require.New(t)

	cliM := systemd.NewMock()
	cliM.On("EnableUnits", []string{"example.service"}, false, true).Return(false, []dbus.EnableUnitFileChange(nil), nil).Once()
	defer cliM.AssertExpectations(t)

	ff := NewEnableUnitAction(cliM)

	action, err := ff("systemd_enable", paramsmap.ParamsMap{
		"name": "example.service",
	})
	r.NoError(err)
	r.Equal("systemd_enable", action.Name())
	r.Equal("systemd_enable: enable unit example.service", action.Description())

	err = action.Execute(context.Background())
	r.NoError(err)

	// invalid options
	_, err = ff("systemd_enable", paramsmap.ParamsMap{})
	r.ErrorContains(err, "error decoding options")
}
