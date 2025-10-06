package systemd

import (
	"context"
	"fmt"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/common/go/types/paramsmap"
	"urus.city/projects/ecomon2/common/systemd"
	"urus.city/projects/hardware/controller/updater/actions"
)

var _ actions.Action = (*reloadAction)(nil)

type reloadAction struct {
	name    string
	systemd systemd.Client
}

// Name returns action short name
func (a *reloadAction) Name() string {
	return a.name
}

// Description returns action description
func (a *reloadAction) Description() string {
	return fmt.Sprintf("%s: reload systemd unit files", a.name)
}

// Execute sends signal to systemd to reload configuration
func (a *reloadAction) Execute(ctx context.Context) error {
	return errors.Wrap(a.systemd.Reload(), "failed to reload systemd unit files")
}

// NewReloadActionFactory returns factory function to instantiate systemd reload actions
func NewReloadActionFactory(cli systemd.Client) actions.ActionFactoryFn {
	return func(name string, options paramsmap.ParamsMap) (actions.Action, error) {
		return &reloadAction{
			name:    name,
			systemd: cli,
		}, nil
	}
}
