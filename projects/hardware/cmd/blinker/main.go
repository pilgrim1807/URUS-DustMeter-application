package main

import (
	"context"
	"flag"
	"time"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"

	"urus.city/projects/hardware/common/go/runmain"
	blConfig "urus.city/projects/hardware/blinker/config"
	"urus.city/projects/hardware/cmd/blinker/config"
	"urus.city/projects/hardware/deviceproxy/api/v1/client"
	engineConfig "urus.city/projects/hardware/engine/config"
	gpioParser "urus.city/projects/hardware/engine/ext/config/gpio/parser"
	"urus.city/projects/hardware/engine/ext/config/source"
	"urus.city/projects/hardware/engine/ext/source/deviceproxy"
)

const (
	defaultConfigPath      = "/etc/ecomon2/blinker.yaml"
	defaultLogLevel        = "debug"
	defaultDeviceProxyAddr = "127.0.0.1:9999"
)

// Application name
var Application = "blinker"

// Version variable to be set via linker
var Version = "Development build(no stamp specified)"

func main() {
	var config string
	var logLevel string
	var deviceProxyAddr string

	flag.StringVar(&config, "config", defaultConfigPath, "blinker configuration file")
	flag.StringVar(&logLevel, "loglevel", defaultLogLevel, "log level")
	flag.StringVar(&deviceProxyAddr, "device-proxy-addr", defaultDeviceProxyAddr, "address of device proxy service")
	flag.Parse()

	log.Infof("running application: %s=%s ...", Application, Version)

	runmain.NewAppBuilder(Application, Version).
		SetLogLevel(logLevel).
		Run(func(app runmain.Context) error {
			return worker(app, config, deviceProxyAddr)
		})
}

func worker(app runmain.Context, configPath string, deviceProxyAddr string) error {
	cfg, err := config.FromYAML(configPath)
	if err != nil {
		return errors.Wrapf(err, "parse config")
	}

	gpio, err := gpioParser.NewParser().
		ParseYAMLFromNode(cfg.GPIOConfig)
	if err != nil {
		log.Error(engineConfig.FormatError(err, configPath, 1))
		return err
	}

	dp, err := initDeviceProxySourceProvider(app, deviceProxyAddr)
	if err != nil {
		return errors.Wrapf(err, "device proxy source provider")
	}

	sfact := engineConfig.NewCoreSourceFactory(
		source.NewSourceFactory(),
		source.NewPollableSourceFactory(
			nil,
			source.NewSerialSourceFactory(),
			gpio,
			nil,
			source.WithDeviceProxySourceProvider(dp),
		),
	)

	blinkerParser := blConfig.NewParser(sfact, gpio)

	res, err := blinkerParser.ParseYAMLFromNode(cfg.BlinkerConfig)
	if err != nil {
		log.Error(engineConfig.FormatError(err, configPath, 1))
		return err
	}

	app.Go("runner", func() error {
		return res.Runner.Run(app.Context())
	})

	for _, rnbl := range res.Runnables {
		app.Go("background-worker", func() error {
			return rnbl(app.Context())
		})
	}

	<-app.Context().Done()

	return nil
}

func initDeviceProxySourceProvider(app runmain.Context, deviceProxyAddr string) (source.DeviceProxySourceProvider, error) {
	deviceProxyClient, err := runDeviceProxyClient(app, deviceProxyAddr)
	if err != nil {
		return nil, errors.Wrap(err, "create device proxy client")
	}

	// just to make sure we don't hang forever
	ctx, cancel := context.WithTimeout(app.Context(), 10*time.Second)
	defer cancel()

	var dp source.DeviceProxySourceProvider

	dp, err = deviceproxy.NewSourceProvider(ctx, deviceProxyClient)
	if err != nil {
		log.Warnf("failed to create device proxy source provider, using 'N/A' implementation instead (error: %v)", err)
		dp = deviceproxy.NewSourceProviderNA()
	}

	return dp, nil
}

func runDeviceProxyClient(app runmain.Context, dialTarget string) (*client.Client, error) {
	configUpdate := make(chan struct{})

	client, err := client.New(app.Context(), dialTarget, client.ServerConfigChangeHandlerFn(func(evt client.ServerConfigChangeEvent) {
		log.Warnf("device proxy config changed: [%v]; quitting", evt)
		close(configUpdate)
	}))
	if err != nil {
		return nil, errors.Wrap(err, "failed to create client")
	}

	app.Go("devicepoxy-config-update-listener", func() error {
		select {
		case <-app.Context().Done():
			return nil
		case <-configUpdate:
			return errors.New("config reload required")
		}
	})

	return client, nil
}
