package systemd

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/go/types/paramsmap"
	"urus.city/projects/ecomon2/common/systemd"
)

func TestReloadAll(t *testing.T) {
	r := require.New(t)

	cliM := systemd.NewMock()
	cliM.On("Reload").Return(nil).Once()

	ff := NewReloadActionFactory(cliM)

	action, err := ff("systemd_reload", paramsmap.ParamsMap{})
	r.NoError(err)
	r.Equal("systemd_reload", action.Name())
	r.Equal("systemd_reload: reload systemd unit files", action.Description())

	err = action.Execute(context.Background())
	r.NoError(err)
	cliM.AssertExpectations(t)
}
