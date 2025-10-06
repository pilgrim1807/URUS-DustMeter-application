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

var _ actions.Action = (*enableUnitAction)(nil)

type enableUnitAction struct {
	name    string
	systemd systemd.Client
	options unitOptions
}

// Name returns action short name
func (a *enableUnitAction) Name() string {
	return a.name
}

// Description returns action description
func (a *enableUnitAction) Description() string {
	return fmt.Sprintf("%s: enable unit %s", a.name, a.options.Name)
}

// Execute enables autoloading of service
func (a *enableUnitAction) Execute(ctx context.Context) error {
	log.Infof("enabling unit %s", a.options.Name)
	_, _, err := a.systemd.EnableUnits(ctx, []string{a.options.Name}, false, true)
	return errors.Wrapf(err, "failed to enable unit `%s`", a.options.Name)
}

// NewEnableUnitAction returns factory function to instantiate systemd restart service actions
func NewEnableUnitAction(cli systemd.Client) actions.ActionFactoryFn {
	return func(name string, options paramsmap.ParamsMap) (actions.Action, error) {
		action := &enableUnitAction{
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
