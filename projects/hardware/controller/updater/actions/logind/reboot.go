package logind

import (
	"context"
	"fmt"

	"github.com/labstack/gommon/log"
	"urus.city/projects/hardware/common/go/types/paramsmap"
	"urus.city/projects/ecomon2/on_premise/utils/systemd/logind"
	"urus.city/projects/hardware/controller/updater/actions"
)

var _ actions.Action = (*reloadAction)(nil)

type reloadAction struct {
	name   string
	logind logind.LogindClient
}

// Name returns action short name
func (a *reloadAction) Name() string {
	return a.name
}

// Description returns action description
func (a *reloadAction) Description() string {
	return fmt.Sprintf("%s: reboot system via systemd", a.name)
}

// Execute reboots the system. Don't expect to return from here!
func (a *reloadAction) Execute(ctx context.Context) error {
	log.Info("rebooting system")
	a.logind.Reboot(false)
	return nil
}

// NewRebootActionFactory returns factory function to instantiate systemd reload actions
func NewRebootActionFactory(cli logind.LogindClient) actions.ActionFactoryFn {
	return func(name string, options paramsmap.ParamsMap) (actions.Action, error) {
		return &reloadAction{
			name:   name,
			logind: cli,
		}, nil
	}
}
