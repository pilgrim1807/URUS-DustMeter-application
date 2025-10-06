package systemd

import (
	"context"
	"testing"

	"github.com/coreos/go-systemd/v22/dbus"
	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/go/types/paramsmap"
	"urus.city/projects/ecomon2/common/systemd"
)

func TestDisableServiceAll(t *testing.T) {
	r := require.New(t)

	cliM := systemd.NewMock()
	cliM.On("DisableUnits", []string{"example.service"}, false).Return([]dbus.DisableUnitFileChange(nil), nil).Once()
	defer cliM.AssertExpectations(t)

	ff := NewDisableUnitAction(cliM)

	action, err := ff("systemd_disable", paramsmap.ParamsMap{
		"name": "example.service",
	})
	r.NoError(err)
	r.Equal("systemd_disable", action.Name())
	r.Equal("systemd_disable: disable unit example.service", action.Description())

	err = action.Execute(context.Background())
	r.NoError(err)

	// invalid options
	_, err = ff("systemd_disable", paramsmap.ParamsMap{})
	r.ErrorContains(err, "error decoding options")
}
