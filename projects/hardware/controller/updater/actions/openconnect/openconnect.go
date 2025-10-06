// Package openconnect implements action for controller updater to configure
// openconnect vpn client.
//
// It takes provided config which is in our own yaml format since
// the client takes configuration from command line options.
// And as such we don't need to run client to validate config.
// Right now we only check for required parameters which is
// server address and vpn protocol. If config parsed and validated
// successfully it copied to controller's openconnect config directory.
package openconnect

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"

	"urus.city/projects/hardware/common/go/helpers/fileutils"
	"urus.city/projects/hardware/common/go/types/paramsmap"
	"urus.city/projects/hardware/controller/updater/actions"
	"urus.city/projects/hardware/vpn/openconnect/wrapper"
)

type openconnectActionConfig struct {
	Config string `mapstructure:"config"`
}

func (c *openconnectActionConfig) Validate() error {
	return validation.ValidateStruct(
		c,
		validation.Field(&c.Config, validation.Required),
	)
}

type configureOpenConnectVPNAction struct {
	name            string
	config          string
	installPath     string
	openconnectConf string
}

var _ actions.Action = (*configureOpenConnectVPNAction)(nil)

func (a *configureOpenConnectVPNAction) Name() string {
	return a.name
}

func (a *configureOpenConnectVPNAction) Description() string {
	return fmt.Sprintf("%s: configure openconnect client using config %s", a.name, a.config)
}

func (a *configureOpenConnectVPNAction) Execute(ctx context.Context) error {
	log.Infof("%s: reading openconnect config", a.name)
	cfg, err := wrapper.FromYAMLFile(a.config)
	if err != nil {
		return errors.Wrap(err, "failed to load openconnect wrapper config")
	}

	log.Infof("%s: installing config", a.name)
	err = a.install(a.config, a.openconnectConf)
	if err != nil {
		return errors.Wrap(err, "failed to install openconnect config")
	}

	certfiles := []string{
		cfg.CAFile,
		cfg.SSLCertificate,
		cfg.SSLKey,
	}

	log.Infof("%s: installing certificates", a.name)
	for _, f := range certfiles {
		if f == "" {
			continue
		}

		err = a.install(f, f)
		if err != nil {
			return errors.Wrap(err, "failed to install certificate file")
		}
	}

	return nil
}

func (a *configureOpenConnectVPNAction) install(src, dst string) error {
	dst = a.dstFilename(dst)

	err := os.MkdirAll(a.installPath, 0755)
	if err != nil {
		return errors.Wrapf(err, "failed to create destination directory `%s`", a.installPath)
	}

	err = fileutils.Copy(src, dst)
	if err != nil {
		return errors.Wrapf(err, "failed to copy %s to %s", src, dst)
	}

	err = os.Chmod(dst, 0600)
	if err != nil {
		return errors.Wrapf(err, "failed to set mode for %s", dst)
	}

	return nil
}

func (a *configureOpenConnectVPNAction) dstFilename(filename string) string {
	return filepath.Join(
		a.installPath,
		filepath.Base(filename),
	)
}

// NewConfigureOpenConnectVPNActionFactory returns factory function to instantiate openconnect configuration action.
func NewConfigureOpenConnectVPNActionFactory(srcDir string, openconnectConf string) actions.ActionFactoryFn {
	return func(name string, options paramsmap.ParamsMap) (actions.Action, error) {
		var cfg openconnectActionConfig

		err := options.ToStruct(&cfg)
		if err != nil {
			return nil, errors.Wrap(err, "error decoding options")
		}

		err = cfg.Validate()
		if err != nil {
			return nil, errors.Wrap(err, "invalid config")
		}

		action := &configureOpenConnectVPNAction{
			name:            name,
			config:          filepath.Join(srcDir, filepath.Base(cfg.Config)),
			installPath:     filepath.Dir(openconnectConf),
			openconnectConf: openconnectConf,
		}

		return action, nil
	}
}
