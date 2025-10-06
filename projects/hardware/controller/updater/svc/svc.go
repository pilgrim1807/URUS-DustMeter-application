package svc

import (
	"context"

	"github.com/pkg/errors"

	"urus.city/projects/ecomon2/on_premise/updates/manager/mount"
	"urus.city/projects/hardware/controller/updater/actions"
	"urus.city/projects/hardware/wirenboard/gpio"
)

// Service ...
type Service interface {
	Run(ctx context.Context) error
}

type service struct {
	parser ConfigParser
	fwBtn  gpio.EventHandler
	mnt    mount.MountProvider

	configFilename string
	hostname       string
}

// New ...
func New(configFilename string, parser ConfigParser, fwbtn gpio.EventHandler) Service {
	return &service{
		configFilename: configFilename,
		parser:         parser,
		fwBtn:          fwbtn,
	}
}

// Run ...
func (s *service) Run(ctx context.Context) error {
	actions, err := s.actionsFromFile(s.configFilename)
	if err != nil {
		return errors.Wrap(err, "failed to parse config")
	}

	_, err = s.fwBtn.Wait(ctx)
	if err != nil {
		return errors.Wrap(err, "failed to obtain event from firmware update button")
	}

	err = s.executeActions(context.Background(), actions)
	if err != nil {
		return errors.Wrap(err, "failed to execute actions")
	}

	return nil
}

func (s *service) actionsFromFile(filename string) ([]actions.Action, error) {
	actions, err := s.parser.ParseYAMLFromFile(filename)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse actions")
	}

	return actions, nil
}

func (s *service) executeActions(ctx context.Context, actions []actions.Action) error {
	for _, action := range actions {
		err := action.Execute(ctx)
		if err != nil {
			return errors.Wrapf(err, "failed to run action %s", action.Description())
		}
	}

	return nil
}
