package openvpn

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"urus.city/projects/hardware/common/go/types/paramsmap"
	"urus.city/projects/hardware/vpn/openvpn"
)

func TestAll(t *testing.T) {
	r := require.New(t)

	tmp, err := os.MkdirTemp("", "")
	r.NoError(err)

	defer func() {
		err := os.RemoveAll(tmp)
		r.NoError(err)
	}()

	opts := paramsmap.ParamsMap{
		"config": "client.ovpn",
	}

	clientM := openvpn.NewClientMock()
	defer clientM.AssertExpectations(t)

	connM := openvpn.NewConnectionMock()
	defer clientM.AssertExpectations(t)

	ff := NewConfigureOpenVPNActionFactory("testdata", func(openvpnBinary, configFilename, managerAddr string, managerPort uint16) openvpn.Client {
		r.Equal(openvpn.DefaultOpenVPNBinary, openvpnBinary)
		r.Equal("testdata/client.ovpn", configFilename)
		r.Equal(managerAddr, "localhost")
		r.Equal(managerPort, uint16(5555))

		return clientM
	}, filepath.Join(tmp, "client.conf"), 5555)

	action, err := ff("openvpn", opts)
	r.NoError(err)
	r.Equal("openvpn", action.Name())
	r.Equal("openvpn: configure openvpn client using config testdata/client.ovpn", action.Description())

	clientM.On("Connect").Return(connM, nil).Once()
	connM.On("State").Return(openvpn.Connected, nil).Once()
	connM.On("Close").Return(nil)

	err = action.Execute(context.Background())
	r.NoError(err)
	r.FileExists(filepath.Join(tmp, "client.conf"))
}

func TestWaitForConnection(t *testing.T) {
	r := require.New(t)

	conn := openvpn.NewConnectionMock()
	ctx, cancel := context.WithCancel(context.Background())

	conn.On("State").Return(openvpn.Wait, nil)

	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel()
	}()

	// stopped by context
	connected, err := waitForConnection(ctx, conn, 1*time.Second)
	r.False(connected)
	r.ErrorIs(err, context.Canceled)

	// timeout
	ctx = context.Background()
	connected, err = waitForConnection(ctx, conn, 1*time.Second)
	r.False(connected)
	r.NoError(err)

	// connection broken
	conn = openvpn.NewConnectionMock()
	conn.On("State").Return("", errors.New("this doesn't work"))

	connected, err = waitForConnection(ctx, conn, 1*time.Second)
	r.False(connected)
	r.ErrorContains(err, "failed to read openvpn state: this doesn't work")

	// a-ok
	conn = openvpn.NewConnectionMock()
	conn.On("State").Return(openvpn.Connected, nil)
	connected, err = waitForConnection(ctx, conn, 1*time.Second)
	r.True(connected)
	r.NoError(err)
}
