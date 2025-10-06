package runmain

import (
	"context"

	"urus.city/common/go/instrumentation/debugsrv"
)

// Context ...
type Context interface {
	Context() context.Context
	SetLivenessCheck(checkFn func() bool) error
	SetReadinessCheck(checkFn func() bool) error
	Go(string, func() error)
}

type appContext struct {
	cfg        ApplicationConfig
	dsrv       *debugsrv.DebugSrv
	taskRunner TaskRunner
}

func newAppContext(taskRunner TaskRunner, cfg ApplicationConfig, dsrv *debugsrv.DebugSrv) Context {
	return &appContext{
		cfg:        cfg,
		dsrv:       dsrv,
		taskRunner: taskRunner,
	}
}

// Context returns go context for error group
func (ac *appContext) Context() context.Context {
	return ac.taskRunner.Context()
}

// SetLivenessCheck sets liveness check handler for debug server
func (ac *appContext) SetLivenessCheck(checkFn func() bool) error {
	if ac.dsrv == nil {
		return ErrNoDebugServer
	}

	ac.dsrv.SetLivenessCheck(checkFn)
	return nil
}

// SetReadinessCheck sets readiness check handler for debug server
func (ac *appContext) SetReadinessCheck(checkFn func() bool) error {
	if ac.dsrv == nil {
		return ErrNoDebugServer
	}

	ac.dsrv.SetReadinessCheck(checkFn)
	return nil
}

// Go runs a function in task runner
func (ac *appContext) Go(name string, fn func() error) {
	ac.taskRunner.Go(name, fn)
}
