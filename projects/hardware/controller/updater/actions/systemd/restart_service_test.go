package systemd

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/go/types/paramsmap"
	"urus.city/projects/ecomon2/common/systemd"
)

func TestRestartServiceAll(t *testing.T) {
	r := require.New(t)

	var wg sync.WaitGroup
	defer wg.Wait()

	cliM := systemd.NewMock()
	cliM.On("RestartUnit", "example.service", "replace", mock.AnythingOfType("chan<- string")).
		Run(systemd.NewAsyncResponseMock(&wg, "done")).
		Return(0, nil, "done", time.Millisecond).Once()

	ff := NewRestartServiceActionFactory(cliM)

	action, err := ff("systemd_restart", paramsmap.ParamsMap{
		"name": "example.service",
	})
	r.NoError(err)
	r.Equal("systemd_restart", action.Name())
	r.Equal("systemd_restart: restart unit example.service", action.Description())

	err = action.Execute(context.Background())
	r.NoError(err)
	cliM.AssertExpectations(t)

	// invalid options
	_, err = ff("systemd_restart", paramsmap.ParamsMap{})
	r.ErrorContains(err, "error decoding options")
}
