// Package openvpn provides a wrapper around openvpn client binary
// designed to run and control openvpn client binary.
//
// This package primary purpose is to provide easy way to try and run openvpn client to validate config from controller update.
package openvpn

import (
	"context"
	"fmt"
	"strconv"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"

	"urus.city/projects/hardware/common/go/command"
)

// DefaultOpenVPNBinary the default path where openvpn binary usually are in linux.
const DefaultOpenVPNBinary = "/usr/sbin/openvpn"

// Client used to start openvpn client.
type Client interface {
	// Connect starts openvpn client and forces it to enable management interface
	// to listen on configured network interface and port.
	Connect(ctx context.Context) (Connection, error)
}

// Connection represents running instance of openvpn client.
// It allows to control it via openvpn management interface.
// It is important to call Close when connection is not needed anymore to stop openvpn client process.
type Connection interface {
	// Close closes openvpn management interface connection and sends SIGTERM to controlled opepnvpn client to stop it.
	Close() error

	// State sends state command via management interface and
	// returns current connection state.
	State(ctx context.Context) (string, error)
}

type client struct {
	openvpnBinary  string
	configFilename string
	managerAddr    string
	managerPort    uint16
	exec           command.Runner
}

var _ Client = (*client)(nil)

// NewClient creates new openvpn client.
func NewClient(openvpnBinary string, configFilename string, managerAddr string, managerPort uint16) Client {
	return newClientWithRunner(command.New(), openvpnBinary, configFilename, managerAddr, managerPort)
}

func newClientWithRunner(runner command.Runner, openvpnBinary string, cfg string, managerAddr string, managerPort uint16) Client {
	return &client{
		openvpnBinary:  openvpnBinary,
		exec:           runner,
		configFilename: cfg,
		managerAddr:    managerAddr,
		managerPort:    managerPort,
	}
}

func (c *client) Connect(ctx context.Context) (Connection, error) {
	cmd, err := c.exec.Run(
		ctx,
		c.openvpnBinary,
		"--config", c.configFilename,
		"--management", c.managerAddr, strconv.Itoa(int(c.managerPort)),
	)
	if err != nil {
		return nil, errors.Wrap(err, "failed to start openvpn client")
	}

	mgr, err := newManager(fmt.Sprintf("%s:%d", c.managerAddr, c.managerPort))
	if err != nil {
		killErr := cmd.Kill()
		if killErr != nil {
			log.Errorf("failed to kill openvpn client: %s", killErr)
		}

		return nil, errors.Wrap(err, "failed to connect to openvpn manager interface")

	}

	return &connection{
		cmd: cmd,
		mgr: mgr,
	}, nil
}

type connection struct {
	cmd command.Command
	mgr Manager
}

var _ Connection = (*connection)(nil)

func (c *connection) State(ctx context.Context) (string, error) {
	return c.mgr.State(ctx)
}

func (c *connection) Close() error {
	mgrErr := c.mgr.Close()
	err := c.cmd.Stop()
	if err != nil {
		return errors.Wrap(err, "error stopping openvpn client")
	}
	return errors.Wrap(mgrErr, "error closing openvpn manager connection")
}
