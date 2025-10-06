package parser

import (
	"urus.city/projects/hardware/common/go/types/paramsmap"
)

// Task stores task configuration
type Task struct {
	Action  string              `yaml:"action"`
	Options paramsmap.ParamsMap `yaml:"options"`
}

// Config stores configured task list
type Config struct {
	Tasks []Task `yaml:"tasks"`
}
