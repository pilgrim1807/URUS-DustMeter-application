package systemd

import (
	"context"
	"fmt"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"

	"urus.city/projects/hardware/common/go/types/paramsmap"
	"urus.city/projects/ecomon2/common/systemd"
	"urus.city/projects/hardware/controller/updater/actions"
)

var _ actions.Action = (*disableUnitAction)(nil)

type disableUnitAction struct {
	name    string
	systemd systemd.Client
	options unitOptions
}

// Name returns action short name
func (a *disableUnitAction) Name() string {
	return a.name
}

// Description returns action description
func (a *disableUnitAction) Description() string {
	return fmt.Sprintf("%s: disable unit %s", a.name, a.options.Name)
}

// Execute disables autoloading of service
func (a *disableUnitAction) Execute(ctx context.Context) error {
	log.Infof("disabling unit %s", a.options.Name)
	_, err := a.systemd.DisableUnits(ctx, []string{a.options.Name}, false)
	return errors.Wrapf(err, "failed to disable unit `%s`", a.options.Name)
}

// NewDisableUnitAction returns factory function to instantiate systemd restart service actions
func NewDisableUnitAction(cli systemd.Client) actions.ActionFactoryFn {
	return func(name string, options paramsmap.ParamsMap) (actions.Action, error) {
		action := &disableUnitAction{
			name:    name,
			systemd: cli,
		}

		err := options.ToStruct(&action.options)
		if err != nil {
			return nil, errors.Wrap(err, "error decoding options")
		}

		return action, nil
	}
}
