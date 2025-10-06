package vipnet

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"

	"urus.city/projects/hardware/common/go/types/paramsmap"
	"urus.city/projects/hardware/controller/updater/actions"
)

type vipnetConfig struct {
	Keyfile  string `mapstructure:"keyfile"`
	Password string `mapstructure:"password"`
}

// Validate validates vipnet config options
func (cfg *vipnetConfig) Validate() error {
	return validation.ValidateStruct(
		cfg,
		validation.Field(&cfg.Keyfile, validation.Required),
	)
}

// CmdFactoryFn creates new exec.Cmd
type CmdFactoryFn = func(ctx context.Context, name string, args ...string) *exec.Cmd

type configureVipnetAction struct {
	name       string
	cmdFactory CmdFactoryFn
	confPath   string
	keyfile    string
	password   string
}

// NewCmd default constructor for vipnetclient command
var NewCmd = exec.CommandContext

// Name returns action short name
func (a *configureVipnetAction) Name() string {
	return a.name
}

// Description returns action description
func (a *configureVipnetAction) Description() string {
	return fmt.Sprintf("%s: configure vipnet using config from %s", a.name, a.keyfile)
}

// Execute runs vipnetclient to install or update vpn configuration
func (a *configureVipnetAction) Execute(ctx context.Context) error {
	log.Info("searching for previously installed vipnet key")
	installed, err := a.isKeyInstalled()
	if err != nil {
		err = errors.Wrap(err, "error accessing keyfile")
		log.Error(err.Error())
		return err
	}

	if installed {
		log.Info("deleting old key")
		err = a.deleteKey(ctx)
		if err != nil {
			err = errors.Wrap(err, "failed to delete key")
			log.Error(err.Error())
			return err
		}
	}

	log.Info("installing new key")
	err = a.installKey(ctx)
	if err != nil {
		log.Errorf("failed to install new key: %s", err)
		return errors.Wrap(err, "failed to install new key")
	}

	log.Info("vipnet key installation successful")
	return nil
}

func (a *configureVipnetAction) isKeyInstalled() (bool, error) {
	_, err := os.Stat(filepath.Join(a.confPath, "etc/user_info.json"))
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (a *configureVipnetAction) deleteKey(ctx context.Context) error {
	return a.executeClient(ctx, []string{
		"deletekeys",
		"--skip-accept",
	})
}

func (a *configureVipnetAction) installKey(ctx context.Context) error {
	args := []string{
		"installkeys",
		// don't start vpn right away to avoid errors
		// if vpn server is not available at the moment of installation
		"--no-start",
		// this is just some stupid shit that writes start command in users .profile
		// which does not make any sense at all since vpn tunnels started by
		// systemd daemon anyway
		"--no-autostart",
	}

	if len(a.password) > 0 {
		args = append(args, "--psw", a.password)
	}

	args = append(args, a.keyfile)

	return a.executeClient(ctx, args)
}

func (a *configureVipnetAction) executeClient(ctx context.Context, args []string) error {
	cmd := a.cmdFactory(ctx, "vipnetclient", args...)
	output, err := cmd.CombinedOutput()
	log.Info(string(output))
	return errors.Wrap(err, "error executing vipnetclient")
}

// NewConfigureVipnetActionFactory returns factory function to instantiate configure vipnet action
func NewConfigureVipnetActionFactory(cmdFactory CmdFactoryFn, confPath string) actions.ActionFactoryFn {
	return func(name string, options paramsmap.ParamsMap) (actions.Action, error) {
		var cfg vipnetConfig

		err := options.ToStruct(&cfg)
		if err != nil {
			return nil, errors.Wrap(err, "failed to parse config")
		}

		err = cfg.Validate()
		if err != nil {
			return nil, errors.Wrap(err, "invalid config")
		}

		return &configureVipnetAction{
			name:       name,
			cmdFactory: cmdFactory,
			confPath:   confPath,
			keyfile:    cfg.Keyfile,
			password:   cfg.Password,
		}, nil
	}
}
