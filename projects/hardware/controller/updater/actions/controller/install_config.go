package controller

import (
	"context"
	"fmt"
	"path/filepath"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"

	"urus.city/projects/hardware/common/go/helpers/fileutils"
	"urus.city/projects/hardware/common/go/types/paramsmap"
	"urus.city/projects/hardware/cmd/controller2/config"
	"urus.city/projects/hardware/controller/updater/actions"
)

type installConfigActionConfig struct {
	Config string `mapstructure:"config"`
}

func (c *installConfigActionConfig) Validate() error {
	return validation.ValidateStruct(
		c,
		validation.Field(&c.Config, validation.Required),
	)
}

type installConfigAction struct {
	name string
	src  string
	dst  string
}

var _ actions.Action = (*installConfigAction)(nil)

func (a *installConfigAction) Name() string {
	return a.name
}

func (a *installConfigAction) Description() string {
	return fmt.Sprintf("%s: install controller configuration", a.name)
}

func (a *installConfigAction) Execute(ctx context.Context) error {
	log.Infof("%s: validating config", a.name)

	_, err := config.FromYAML(a.src)
	if err != nil {
		log.Errorf("%s: failed to parse config: %s", a.name, err)
		return errors.Wrapf(err, "parse config")
	}

	log.Warnf("%s: config is only checked to be a valid YAML file, no smart validation of any kind", a.name)
	log.Infof("%s: installing config", a.name)

	err = fileutils.Copy(a.src, a.dst)
	if err != nil {
		return errors.Wrapf(err, "failed to copy file %s to %s", a.src, a.dst)
	}

	return nil
}

// NewInstallConfigActionFactory returns factory function to instantiate the install controller configuration action.
func NewInstallConfigActionFactory(srcDir string, controllerConf string) actions.ActionFactoryFn {
	return func(name string, options paramsmap.ParamsMap) (actions.Action, error) {
		var cfg installConfigActionConfig

		err := options.ToStruct(&cfg)
		if err != nil {
			return nil, errors.Wrap(err, "error decoding config")
		}

		err = cfg.Validate()
		if err != nil {
			return nil, errors.Wrap(err, "invalid config'")
		}

		action := &installConfigAction{
			name: name,
			src:  filepath.Join(srcDir, cfg.Config),
			dst:  controllerConf,
		}

		return action, nil
	}
}
