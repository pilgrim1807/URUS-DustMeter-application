package actions

import (
	"context"

	"urus.city/projects/hardware/common/go/types/paramsmap"
)

// Action is an interface to execute actions. It must be implemented by every action.
type Action interface {
	Name() string
	Description() string
	Execute(ctx context.Context) error
}

// ActionFactoryFn is a factory function type to instantiate an action.
type ActionFactoryFn func(name string, options paramsmap.ParamsMap) (Action, error)
