package runmain

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/kelseyhightower/envconfig"
	log "github.com/sirupsen/logrus"

	"urus.city/common/go/instrumentation/debugsrv"
	"urus.city/common/go/instrumentation/jaeger"
	"urus.city/common/go/structdump"
)

// DefaultConfig ...
type DefaultConfig struct {
	DebugOptions
}

// ErrNoDebugServer ...
var ErrNoDebugServer = errors.New("Can't set liveness check handler without debug server, call WithDebugServer() first")

// AppBuilder ...
type AppBuilder interface {
	WithExitTimeout(timeout time.Duration) AppBuilder
	WithEnvConfig(prefix string, cfg ApplicationConfig) AppBuilder
	WithDebugServer() AppBuilder
	SetLogLevel(string) AppBuilder
	Run(fn func(app Context) error)
}

// NewAppBuilder creates and initailizes new app runner instance.
func NewAppBuilder(name, version string) AppBuilder {
	return &appBuilder{
		name:        name,
		version:     version,
		exitTimeout: 10 * time.Second,
		cfg: &DefaultConfig{
			DebugOptions: DebugOptions{},
		},
	}
}

type appBuilder struct {
	version       string
	cfg           ApplicationConfig
	name          string
	confPrefix    string
	debugServer   bool
	logLevel      string
	withEnvConfig bool
	withLogLevel  bool
	exitTimeout   time.Duration
}

func (app *appBuilder) WithExitTimeout(timeout time.Duration) AppBuilder {
	app.exitTimeout = timeout
	return app
}

func (app *appBuilder) SetLogLevel(s string) AppBuilder {
	app.logLevel = s
	app.withLogLevel = true

	return app
}

// WithEnvConfig processes environment variables into application configuration.
// Calling this method is mandatory.
func (app *appBuilder) WithEnvConfig(prefix string, cfg ApplicationConfig) AppBuilder {
	app.confPrefix = prefix
	app.cfg = cfg

	app.withEnvConfig = true

	return app
}

// WithDebugServer enables debug server for application
func (app *appBuilder) WithDebugServer() AppBuilder {
	app.debugServer = true
	return app
}

// Run runs main function
func (app *appBuilder) Run(fn func(appCtx Context) error) {
	app.mustBuild()
	shutdownSignal := app.setupSignals()

	var dsrv *debugsrv.DebugSrv

	if app.debugServer {
		dsrv = debugsrv.New(app.name, app.version, app.cfg.GetDebugSrvHTTPAddr())
	}

	runner := NewTaskRunner(context.Background(), app.exitTimeout)

	appCtx := newAppContext(runner, app.cfg, dsrv)

	if dsrv != nil {
		runner.Go("debug-server", func() error {
			if err := dsrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				return fmt.Errorf("error running debug server: %v", err)
			}
			return nil
		})
	}

	runner.Go("main", func() error {
		defer runner.Stop()
		return fn(appCtx)
	})

	// Wait for interrupt signal or main completition and shutdown app context
	runner.Go("signal-handler", func() error {
		select {
		case <-shutdownSignal:
			runner.Stop()
		case <-runner.Context().Done():
		}
		return nil
	})

	if dsrv != nil {
		runner.OnContextDone(func(ctx context.Context) {
			dsrv.Shutdown(ctx)
		})
	}

	if err := runner.Wait(); err != nil {
		panic(err)
	}
}

// mustBuild makes sanity checks and initializes application context.
// Method performs all required initialization like loading config, configuring logging,
// starting debug server etc and panics if somethings goes wrong.
func (app *appBuilder) mustBuild() {
	if app.withEnvConfig {
		if err := app.processEnvConfig(); err != nil {
			panic(err)
		}
	}

	if err := app.setupLogger(); err != nil {
		panic(err)
	}

	if err := app.setupInstruments(); err != nil {
		panic(err)
	}
}

func (app *appBuilder) processEnvConfig() error {
	// Process config from environment.
	if err := envconfig.Process(app.confPrefix, app.cfg); err != nil {
		return err
	}

	if err := app.cfg.Validate(); err != nil {
		return fmt.Errorf("failed to validate config: %v", err)
	}

	structdump.DumpMasked(app.cfg)

	return nil
}

func (app *appBuilder) setupSignals() <-chan os.Signal {
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	return sig
}

func (app *appBuilder) setupLogger() error {
	lvl, err := log.ParseLevel(app.getLogLevel())
	if err != nil {
		return err
	}

	log.SetLevel(lvl)
	return nil
}

// getLogLevel handles the following log level configuration by priorities:
//   - log level set right with builder via SetLogLevel() method
//   - log level from configuration params
//   - fallback to default error level
//
func (app *appBuilder) getLogLevel() string {
	if app.withLogLevel {
		return app.logLevel
	}

	if app.withEnvConfig {
		return app.cfg.GetLogLevel()
	}

	return "error"
}

func (app *appBuilder) setupInstruments() error {
	// Setup jager tracing.
	instCfg := app.cfg.GetInstrumentationParams()
	if instCfg.JaegerEnabled {
		err := jaeger.SetupJaegerExporter(jaeger.ExporterOptions{
			ApplicationName: app.name,
			Endpoint:        instCfg.JaegerEndpoint,
		})

		if err != nil {
			return err
		}
	} else {
		jaeger.DisableTracing()
	}

	return nil
}
