// Package openconnect provides a wrapper around openconnect client binary
// designed to run and control openconnect client binary.
//
// This package primary purpose is to provide a way to run openconnect client from systemd or some other superviser.
// It is needed because the client binary need to interact with stdio to read user's password and this can't be done with
// systemd without some extra help.
package openconnect

import (
	"context"
	"fmt"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"

	"urus.city/projects/hardware/common/go/command"
)

// Client used to start openvpn client.
type Client interface {
	// Connect starts openvpn client and forces it to enable management interface
	// to listen on configured network interface and port.
	Connect(ctx context.Context) (Connection, error)
}

type client struct {
	cfg  Config
	exec command.Runner
}

var _ Client = (*client)(nil)

// NewClient creates new openconnect client instance.
func NewClient(cfg Config) (Client, error) {
	return newWithRunner(cfg, command.New(
		command.WithStdinPipe(),
		command.WithStdoutPipe(),
		command.WithStderrPipe(),
	))
}

func newWithRunner(cfg Config, runner command.Runner) (Client, error) {
	err := cfg.Validate()
	if err != nil {
		return nil, errors.Wrap(err, "invalid config")
	}

	return &client{
		cfg:  cfg,
		exec: runner,
	}, nil
}

// Connect runs the openconnect client binary.
func (cli *client) Connect(ctx context.Context) (Connection, error) {
	args, err := cli.cfg.CommandLineArgs()
	if err != nil {
		return nil, errors.Wrap(err, "invalid config")
	}

	cmd, err := cli.exec.Run(ctx, cli.cfg.Client, args...)
	if err != nil {
		return nil, errors.Wrap(err, "failed to start openconnect client")
	}

	if cli.cfg.Password != "" {
		_, err := fmt.Fprintln(cmd.Stdin(), cli.cfg.Password)
		if err != nil {
			err1 := cmd.Stop()
			if err1 != nil {
				log.Errorf("failed to stop openconnect client: %s", err1)
			}
			return nil, errors.Wrap(err, "failed to send password to openconnect client")
		}
	}

	return newConnection(cmd), nil
}
