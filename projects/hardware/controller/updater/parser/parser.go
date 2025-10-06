package parser

import (
	"github.com/pkg/errors"

	"urus.city/projects/hardware/common/yamlconfig"
	"urus.city/projects/hardware/controller/updater/actions"
)

// Parser parses configuration into list of actions
type Parser struct {
	yamlconfig.Parser[Config, []actions.Action]

	factories map[string]actions.ActionFactoryFn
}

// New creates new parser instance
func New(factories map[string]actions.ActionFactoryFn) *Parser {
	p := &Parser{
		factories: factories,
	}

	p.Parser = yamlconfig.NewParser(p.parseConfig)

	return p
}

func (p *Parser) parseConfig(cfg Config) ([]actions.Action, error) {
	var actions []actions.Action

	for _, task := range cfg.Tasks {
		factory, ok := p.factories[task.Action]
		if !ok {
			return nil, errors.Errorf("unknown action `%s`", task.Action)
		}

		action, err := factory(task.Action, task.Options)
		if err != nil {
			return nil, errors.Wrapf(err, "failed to create action `%s` with options: %v", task.Action, task.Options)
		}

		actions = append(actions, action)
	}

	return actions, nil
}
