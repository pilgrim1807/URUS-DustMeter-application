package svc

import (
	"urus.city/projects/hardware/controller/updater/actions"
)

// ConfigParser ...
type ConfigParser interface {
	ParseYAMLFromFile(string) ([]actions.Action, error)
}
