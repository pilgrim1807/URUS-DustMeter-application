// Package openvpn implements action for controller update to configure
// openvpn service client.
//
// It takes provided config, validates it and if everything is ok,
// copies it in controller's openvpn config directory.
// Since openvpn don't provide any means to validate the config
// the only thing to do is to try and run openvpn with it.
// If config is invalid then openvpn will exit with error or else
// it will continue running.
//
// When openvpn started there is two ways to determine if
// it parsed config and all is good.
// First is to read stdin/stderr streams which is
// not a best idea since openvpn logs are a complete debug mess.
// And the other way is to force the client to open TCP socket for management
// interface and connect to it.
//
// Technically there is no need to do anything else if the socket connection is established
// since if management interface is ready then all is good.
//
// But since we already connected to the client so as a bonus we wait for vpn connection to
// be completely established and report in logs if there is some connection issues.
package openvpn

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/labstack/gommon/log"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/common/go/types/paramsmap"
	"urus.city/projects/hardware/controller/updater/actions"
	"urus.city/projects/hardware/vpn/openvpn"
)

// NewClientFn ...
type NewClientFn func(openvpnBinary string, configFilename string, managerAddr string, managerPort uint16) openvpn.Client

type ovpnConfig struct {
	Config string `mapstructure:"config"`
}

// Validate ...
func (c *ovpnConfig) Validate() error {
	return validation.ValidateStruct(
		c,
		validation.Field(&c.Config, validation.Required),
	)
}

type configureOpenVPNAction struct {
	name           string
	config         string
	installPath    string
	managementPort uint16
	client         openvpn.Client
}

var _ actions.Action = (*configureOpenVPNAction)(nil)

func (a *configureOpenVPNAction) Name() string {
	return a.name
}

func (a *configureOpenVPNAction) Description() string {
	return fmt.Sprintf("%s: configure openvpn client using config %s", a.name, a.config)
}

func (a *configureOpenVPNAction) Execute(ctx context.Context) error {
	log.Infof("%s: runinng openvpn client to validate config", a.name)
	conn, err := a.client.Connect(ctx)
	if err != nil {
		return errors.Wrap(err, "failed to start openvpn client")
	}
	defer func() {
		err := conn.Close()
		if err != nil {
			log.Errorf("%s: openvpn disconnect error: %s", a.name, err)
		}
	}()

	log.Infof("%s: waiting for connection", a.name)
	connected, err := waitForConnection(ctx, conn, 30*time.Second)
	if err != nil {
		return errors.Wrap(err, "failed to access openvpn management interface")
	}

	if !connected {
		log.Warnf("%s: config appears to be valid but VPN connection can not be established")
	}

	log.Infof("%s: installing config", a.name)
	err = a.installConfig()
	if err != nil {
		return errors.Wrap(err, "failed to copy config")
	}

	return nil
}

func (a *configureOpenVPNAction) installConfig() error {
	src, err := os.Open(a.config)
	if err != nil {
		return errors.Wrapf(err, "failed to open config %s for reading", a.config)
	}

	dst, err := os.Create(a.installPath)
	if err != nil {
		return errors.Wrapf(err, "failed to create %s", a.installPath)
	}

	_, err = io.Copy(dst, src)
	if err != nil {
		return errors.Wrap(err, "failed to copy config file")
	}
	return nil
}

func waitForConnection(ctx context.Context, conn openvpn.Connection, timeout time.Duration) (bool, error) {
	t := time.After(timeout)

	for {
		select {
		case <-ctx.Done():
			return false, ctx.Err()
		case <-t:
			// Timeout does not indicate that we have and invalid config.
			// It may show that we have some connectivity issues which is
			// somewhat expected. So we are gonna just log the error message
			// to make user aware of a problem and ignore the error.
			return false, nil
		default:
			state, err := conn.State(ctx)
			if err != nil {
				// the error here means that client stopped unexpectedly
				// and that is most likely bad client config.
				return false, errors.Wrap(err, "failed to read openvpn state")
			}
			if state == openvpn.Connected {
				return true, nil
			}
			time.Sleep(200 * time.Millisecond)
		}
	}
}

// NewConfigureOpenVPNActionFactory returns factory function to instantiate openvpn configuration action.
func NewConfigureOpenVPNActionFactory(srcDir string, newClientFn NewClientFn, installPath string, managementPort uint16) actions.ActionFactoryFn {
	return func(name string, options paramsmap.ParamsMap) (actions.Action, error) {
		var cfg ovpnConfig

		err := options.ToStruct(&cfg)
		if err != nil {
			return nil, errors.Wrap(err, "error decoding options")
		}

		err = cfg.Validate()
		if err != nil {
			return nil, errors.Wrap(err, "invalid config")
		}

		srcConfig := filepath.Join(srcDir, cfg.Config)

		action := &configureOpenVPNAction{
			name:        name,
			config:      srcConfig,
			installPath: installPath,
			client:      newClientFn(openvpn.DefaultOpenVPNBinary, srcConfig, "localhost", managementPort),
		}

		return action, nil
	}
}
