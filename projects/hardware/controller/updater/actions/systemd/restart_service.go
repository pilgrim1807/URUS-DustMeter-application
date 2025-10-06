package systemd

import (
	"context"
	"fmt"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/common/go/types/paramsmap"
	"urus.city/projects/ecomon2/common/systemd"
	"urus.city/projects/hardware/controller/updater/actions"
)

var _ actions.Action = (*restartServiceAction)(nil)

type restartServiceAction struct {
	name    string
	systemd systemd.Client
	options unitOptions
}

// Name returns action short name
func (a *restartServiceAction) Name() string {
	return a.name
}

// Description returns action description
func (a *restartServiceAction) Description() string {
	return fmt.Sprintf("%s: restart unit %s", a.name, a.options.Name)
}

// Execute sends signal to systemd to restart system service
func (a *restartServiceAction) Execute(ctx context.Context) error {
	return errors.Wrap(systemd.RestartUnit(ctx, a.systemd, a.options.Name), "faild to restart unit")
}

// NewRestartServiceActionFactory returns factory function to instantiate systemd restart service actions
func NewRestartServiceActionFactory(cli systemd.Client) actions.ActionFactoryFn {
	return func(name string, options paramsmap.ParamsMap) (actions.Action, error) {
		action := &restartServiceAction{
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
