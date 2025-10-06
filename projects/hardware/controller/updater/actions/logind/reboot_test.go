package logind

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/ecomon2/on_premise/utils/systemd/logind"
)

func TestAll(t *testing.T) {
	r := require.New(t)

	cliM := logind.NewMock()
	cliM.On("Reboot", false).Return(nil).Once()
	defer cliM.AssertExpectations(t)

	ff := NewRebootActionFactory(cliM)

	action, err := ff("reboot", nil)
	r.NoError(err)
	r.Equal("reboot", action.Name())
	r.Equal("reboot: reboot system via systemd", action.Description())

	err = action.Execute(context.Background())
	r.NoError(err)
}
