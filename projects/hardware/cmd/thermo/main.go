package main

import (
	"context"
	"flag"
	"net"
	"time"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"

	"urus.city/projects/hardware/common/go/runmain"
	"urus.city/projects/hardware/cmd/thermo/config"
	"urus.city/projects/hardware/deviceproxy/api/v1/client"
	ecfg "urus.city/projects/hardware/engine/config"
	cfact "urus.city/projects/hardware/engine/config/factory"
	"urus.city/projects/hardware/engine/config/parsed"
	gpioParser "urus.city/projects/hardware/engine/ext/config/gpio/parser"
	pSrcs "urus.city/projects/hardware/engine/ext/config/source/pollable_sources"
	"urus.city/projects/hardware/engine/ext/config/source/sensor/dummy"
	"urus.city/projects/hardware/engine/ext/source/deviceproxy"
	"urus.city/projects/hardware/engine/source"
	"urus.city/projects/hardware/thermo/api/v1/server"
	"urus.city/projects/hardware/thermo/conditions/factory"
	thermoParser "urus.city/projects/hardware/thermo/config"
)

// Application name
var Application = "thermo"

// Version variable to be set via linker
var Version = "Development build(no stamp specified)"

// defaults
const (
	defaultConfig          = "/etc/ecomon2/thermo.yaml"
	defaultDeviceProxyAddr = "127.0.0.1:9999"
	defaultGRPCAddr        = "127.0.0.1:9998"
)

var (
	loglevel        string
	configPath      string
	deviceProxyAddr string
	grpcServerAddr  string
)

func main() {
	flag.StringVar(&loglevel, "loglevel", "debug", "log level")
	flag.StringVar(&configPath, "config", defaultConfig, "config file")
	flag.StringVar(&deviceProxyAddr, "device-proxy", defaultDeviceProxyAddr, "device-proxy address")
	flag.StringVar(&grpcServerAddr, "grpc-addr", defaultGRPCAddr, "address for GRPC api")
	flag.Parse()

	log.Infof("running application: %s=%s ...", Application, Version)

	runmain.NewAppBuilder(Application, Version).
		SetLogLevel(loglevel).
		Run(func(app runmain.Context) error {
			return worker(app)
		})
}

func worker(app runmain.Context) error {
	cfg, err := config.FromYAML(configPath)
	if err != nil {
		return err
	}

	gpio, err := gpioParser.NewParser().ParseYAMLFromNode(cfg.GPIO)
	if err != nil {
		log.Error(ecfg.FormatError(err, configPath, 1))
		return err
	}

	dpp, err := initDeviceProxySourceProvider(app, deviceProxyAddr)
	if err != nil {
		return errors.Wrap(err, "init device proxy source provider")
	}

	pSrcFactory := cfact.MapFactory[parsed.Unit, source.PollableSource]{
		"generator::static": cfact.MapParams(pSrcs.NewStaticGeneratorFactoryFn(dummy.NewStaticGenerator)),
		"proxy":             cfact.MapParams(pSrcs.NewDeviceProxySourceFactoryFn(dpp)),
	}

	srcFactory := ecfg.NewCoreSourceFactory(nil, pSrcFactory)

	parser := thermoParser.NewParser(
		srcFactory,
		factory.NewConditionFactory(),
		gpio,
	)

	res, err := parser.ParseYAMLFromNode(cfg.Thermo)
	if err != nil {
		log.Error(ecfg.FormatError(err, configPath, 1))
		return err
	}

	defer func() {
		err := res.Heater.Switch(false)
		if err != nil {
			log.Errorf("failed to disable heater: %s", err)
		}
	}()

	apiSrv := server.New(res.Heater)

	app.Go("grpc-api", func() error {
		l, err := net.Listen("tcp", grpcServerAddr)
		if err != nil {
			return errors.Wrapf(err, "open listening socket on `%s`", grpcServerAddr)
		}

		err = apiSrv.Serve(l)
		return errors.Wrap(err, "api server")
	})

	app.Go("grpc-api-on-shutdown", func() error {
		<-app.Context().Done()
		apiSrv.GracefulStop()
		return nil
	})

	err = res.Runner.Run(app.Context())
	if err != nil {
		return errors.Wrap(err, "runner exited with error")
	}

	return nil
}

func initDeviceProxySourceProvider(app runmain.Context, deviceProxyAddr string) (pSrcs.DeviceProxySourceProvider, error) {
	deviceProxyClient, err := runDeviceProxyClient(app, deviceProxyAddr)
	if err != nil {
		return nil, errors.Wrap(err, "create device proxy client")
	}

	// just to make sure we don't hang forever
	ctx, cancel := context.WithTimeout(app.Context(), 10*time.Second)
	defer cancel()

	var dp pSrcs.DeviceProxySourceProvider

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
