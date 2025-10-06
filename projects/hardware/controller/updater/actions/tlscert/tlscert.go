// Package tlscert contains action to install
// TLS certificate files for controller pull api
package tlscert

import (
	"context"
	"crypto/tls"
	"fmt"
	"os"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"

	"urus.city/projects/hardware/common/go/helpers/fileutils"
	"urus.city/projects/hardware/common/go/types/paramsmap"
	"urus.city/projects/hardware/controller/updater/actions"
)

type installTLSCertificateActionConfig struct {
	Certificate string `mapstructure:"certificate"`
	Key         string `mapstructure:"key"`
}

func (c *installTLSCertificateActionConfig) Validate() error {
	return validation.ValidateStruct(
		c,
		validation.Field(&c.Certificate, validation.Required),
		validation.Field(&c.Key, validation.Required),
	)
}

type installTLSCertificateAction struct {
	name string

	srcCertFile string
	srcKeyFile  string

	dstCertFile string
	dstKeyFile  string
}

var _ actions.Action = (*installTLSCertificateAction)(nil)

func (a *installTLSCertificateAction) Name() string {
	return a.name
}

func (a *installTLSCertificateAction) Description() string {
	return fmt.Sprintf("%s: install pull api tls certificates", a.name)
}

func (a *installTLSCertificateAction) Execute(ctx context.Context) error {
	log.Infof("%s: validating ssl certificate files", a.name)
	_, err := tls.LoadX509KeyPair(a.srcCertFile, a.srcKeyFile)
	if err != nil {
		return errors.Wrap(err, "failed to parse certificate files")
	}

	log.Infof("%s: installing ssl certificate files", a.name)

	err = fileutils.Copy(a.srcCertFile, a.dstCertFile)
	if err != nil {
		return errors.Wrap(err, "failed to install certificate")
	}

	err = os.Chmod(a.dstCertFile, 0600)
	if err != nil {
		return errors.Wrap(err, "failed to set mode for certificate")
	}

	err = fileutils.Copy(a.srcKeyFile, a.dstKeyFile)
	if err != nil {
		return errors.Wrap(err, "failed to install certificate key")
	}

	err = os.Chmod(a.dstKeyFile, 0400)
	if err != nil {
		return errors.Wrap(err, "failed to set mode for certificate key")
	}

	return nil
}

// NewInstallTLSCertificateActionFactory returns factory function to instantiate install tls certificate configuration action.
func NewInstallTLSCertificateActionFactory(dstCertFile string, dstKeyFile string) actions.ActionFactoryFn {
	return func(name string, options paramsmap.ParamsMap) (actions.Action, error) {
		var cfg installTLSCertificateActionConfig

		err := options.ToStruct(&cfg)
		if err != nil {
			return nil, errors.Wrap(err, "error decoding options")
		}

		if err = cfg.Validate(); err != nil {
			return nil, errors.Wrap(err, "invalid config")
		}

		action := &installTLSCertificateAction{
			name: name,

			srcCertFile: cfg.Certificate,
			srcKeyFile:  cfg.Key,

			dstCertFile: dstCertFile,
			dstKeyFile:  dstKeyFile,
		}

		return action, nil
	}
}
