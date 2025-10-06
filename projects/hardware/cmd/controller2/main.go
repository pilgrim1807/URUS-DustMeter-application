package main

import (
	"context"
	"flag"
	"net/http"
	"os"
	"time"

	"github.com/pkg/errors"
	"github.com/samber/lo"
	log "github.com/sirupsen/logrus"

	g "urus.city/projects/hardware/common/go/generics"
	"urus.city/projects/hardware/common/go/runmain"
	"urus.city/projects/hardware/common/go/serde"
	"urus.city/projects/hardware/common/go/sync/timers"
	"urus.city/projects/hardware/cmd/controller2/config"
	"urus.city/projects/hardware/deviceproxy/api/v1/client"
	engineConfig "urus.city/projects/hardware/engine/config"
	"urus.city/projects/hardware/engine/data"
	dserde "urus.city/projects/hardware/engine/data/serde"
	extAggrs "urus.city/projects/hardware/engine/ext/config/aggregate"
	gpioParser "urus.city/projects/hardware/engine/ext/config/gpio/parser"
	"urus.city/projects/hardware/engine/ext/config/locator"
	extProcs "urus.city/projects/hardware/engine/ext/config/processor"
	"urus.city/projects/hardware/engine/ext/config/serial/parser"
	"urus.city/projects/hardware/engine/ext/config/sink"
	"urus.city/projects/hardware/engine/ext/config/source"
	ps "urus.city/projects/hardware/engine/ext/config/source/pollable_sources"
	"urus.city/projects/hardware/engine/ext/source/deviceproxy"
	"urus.city/projects/hardware/engine/processor"
	"urus.city/projects/hardware/kv/push/qregistry"
	apiserver "urus.city/projects/hardware/pull/api/server"
	"urus.city/projects/hardware/pull/tsdbregistry"
	"urus.city/projects/hardware/sensors/linux/cpu"
	"urus.city/projects/hardware/sensors/w1"
	thermo "urus.city/projects/hardware/thermo/api/v1/client"
)

const (
	envConfigPrefix = "controller"

	bboltAggrStateDBFilename  = "aggregate_state.db"
	bboltTimeseriesDBFilename = "timeseries.db"
	bboltQueuesDBFilename     = "queues.db"
	bboltTTLCleanupInterval   = 1 * time.Minute

	sqliteAggrStateDBFilename  = "aggregate_state.sqlite"
	sqliteTimeseriesDBFilename = "timeseries.sqlite"
	sqliteQueuesDBFilename     = "queues.sqlite"
	sqliteTTLCleanupInterval   = 1 * time.Minute

	badgerDBDir                 = "badger_data"
	badgerRunValueLogGCInterval = 20 * time.Minute

	defaultConfigPath        = "/etc/ecomon2/controller.yaml"
	defaultDataDir           = "/var/lib/ecomon2/controller-data"
	defaultPullAPIAddr       = ":8080"
	defaultPullAPIAddrTLS    = ":8443"
	defaultDeviceProxyAddr   = "127.0.0.1:9999"
	defaultThermoAddr        = "127.0.0.1:9998"
	namespaceCleanupInterval = 30 * time.Minute
)

// Application name
var Application = "controller"

// Version variable to be set via linker
var Version = "Development build(no stamp specified)"

func main() {
	var path string
	var tlsCertFile string
	var tlsKeyFile string
	var dataDir string
	var pullAPIAddr string
	var pullAPIAddrTLS string
	var loglevel string
	var deviceProxyEnabled bool
	var deviceProxyAddr string
	var kvdbBackendS string
	var thermoEnabled bool
	var thermoAddr string

	// using a local flagset here, because something in badger
	// or its dependencies sets a lot of global flags for some reason
	flagset := flag.NewFlagSet(os.Args[0], flag.ExitOnError)

	flagset.StringVar(&path, "config", defaultConfigPath, "ecomon2-controller configuration file")
	flagset.StringVar(&tlsCertFile, "certificate", "", "ecomon2-controller TLS certificate file")
	flagset.StringVar(&tlsKeyFile, "certificate-key", "", "ecomon2-controller TLS certificate key file")
	flagset.StringVar(&dataDir, "data-dir", defaultDataDir, "ecomon2-controller data directory")
	flagset.StringVar(&pullAPIAddr, "pull-api-addr", defaultPullAPIAddr, "ecomon2-controller HTTP Pull API address")
	flagset.StringVar(&pullAPIAddrTLS, "pull-api-addr-tls", defaultPullAPIAddrTLS, "ecomon2-controller HTTPS Pull API address")
	flagset.BoolVar(&deviceProxyEnabled, "device-proxy-enabled", false, "indicates whether device proxy sources should be allowed (requires a running device proxy service)")
	flagset.StringVar(&deviceProxyAddr, "device-proxy-addr", defaultDeviceProxyAddr, "address of device proxy service")
	flagset.StringVar(&kvdbBackendS, "kvdb-backend", string(kvdbBackendBbolt), "kvdb backend: one of {bbolt, badger, sqlite}; default=bbolt")
	flagset.StringVar(&loglevel, "loglevel", "debug", "log level")
	flagset.BoolVar(&thermoEnabled, "thermo-enabled", false, "indicates whether client to thermo service should be allowed (requires a running thermo service)")
	flagset.StringVar(&thermoAddr, "thermo-addr", defaultThermoAddr, "address of thermo service")
	flagset.Parse(os.Args[1:])

	if !lo.Contains(
		[]kvdbBackend{kvdbBackendBbolt, kvdbBackendBadger, kvdbBackendSQLite},
		kvdbBackend(kvdbBackendS),
	) {

		flagset.Usage()
		log.Fatalf("unknown kvdb backend: %v", kvdbBackendS)
	}

	log.Infof("running application: %s=%s ...", Application, Version)
	runmain.NewAppBuilder(Application, Version).
		SetLogLevel(loglevel).
		Run(func(app runmain.Context) error {
			return worker(
				app,
				path,
				dataDir,
				pullAPIAddr,
				tlsCertFile,
				tlsKeyFile,
				deviceProxyEnabled,
				deviceProxyAddr,
				kvdbBackend(kvdbBackendS),
				thermoEnabled,
				thermoAddr,
			)
		})
}

func worker(
	app runmain.Context,
	configPath string,
	dataDir string,
	pullAPIAddr string,
	tlsCertFile string,
	tlsKeyFile string,
	deviceProxyEnabled bool,
	deviceProxyAddr string,
	kvdbBackend kvdbBackend,
	thermoEnabled bool,
	thermoAddr string,
) error {
	cfg, err := config.FromYAML(configPath)
	if err != nil {
		return errors.Wrapf(err, "parse config")
	}

	serialParser := parser.NewParser()
	pm, err := serialParser.ParseYAMLFromNode(cfg.PortsConfig)
	if err != nil {
		log.Error(engineConfig.FormatError(err, configPath, 1))
		return err
	}

	gpio, err := gpioParser.NewParser().
		ParseYAMLFromNode(cfg.GPIOConfig)
	if err != nil {
		log.Error(engineConfig.FormatError(err, configPath, 1))
		return err
	}

	w1devs, err := w1.EnumerateDevices()
	if err != nil {
		return errors.Wrap(err, "enumerate w1 devices")
	}

	thermometers := lo.FilterMap(
		w1devs,
		func(dev w1.Device, _ int) (string, bool) {
			return dev.Path, dev.Driver == w1.W1Therm
		},
	)
	log.Debugf("found thermometers: %v", thermometers)

	stor, err := initStorage(app, kvdbBackend, dataDir)
	if err != nil {
		return errors.Wrapf(err, "init storage")
	}

	tsdbRegistry, err := tsdbregistry.New(tsdbregistry.Params[float64]{
		RootDB: stor.TimeseriesData,
		SerDe:  &serde.Float64{},
	})
	if err != nil {
		return errors.Wrapf(err, "init tsdb registry")
	}

	qRegistry := qregistry.New[*data.ImmutableData](
		stor.RetryQueues,
		&dserde.ImmutableDataProtobuf{},
	)

	sfOptions, err := g.UseSomeWithError(
		// add device proxy source provider if enabled
		g.UseEF(
			func() (source.PollableSourceFactoryOption, error) {
				dp, err := initDeviceProxySourceProvider(app, deviceProxyAddr)
				if err != nil {
					return nil, errors.Wrapf(err, "device proxy source provider")
				}

				return source.WithDeviceProxySourceProvider(dp), nil
			},
		).If(deviceProxyEnabled),
		g.UseEF(
			func() (source.PollableSourceFactoryOption, error) {
				client, err := thermo.New(app.Context(), thermoAddr)
				if err != nil {
					return nil, errors.Wrapf(err, "thermo client")
				}

				return source.WithThermoClient(client), nil
			},
		).If(thermoEnabled),
		g.UseE(source.WithADCInputProvider(ps.NewADCInputProvider())),
		g.UseE(source.WithCPUStatsProvider(cpu.NewStatsProvider())),
	)
	if err != nil {
		return errors.Wrapf(err, "init pollable source factory options")
	}

	runnerParser := engineConfig.NewParser(
		source.NewSourceFactory(),
		source.NewPollableSourceFactory(
			pm,
			source.NewSerialSourceFactory(),
			gpio,
			thermometers,
			sfOptions...),
		extProcs.NewProcessorFactory,
		extAggrs.NewAggregateFactory(),
		sink.NewSinkFactory(),
		locator.NewLocatorFactory(pm),
		processor.NewKVDatabaseStore(stor.AggregateState),
		tsdbRegistry,
		qRegistry,
	)

	rnr, err := runnerParser.ParseYAMLFromNode(cfg.RunnerConfig)
	if err != nil {
		log.Error(engineConfig.FormatError(err, configPath, 1))
		return err
	}

	err = runPullAPIServer(app, tsdbRegistry.ListDatabases(), pullAPIAddr, defaultPullAPIAddrTLS, cfg.PullAPIToken, cfg.PullAPIHTTPS, tlsCertFile, tlsKeyFile)
	if err != nil {
		return errors.Wrapf(err, "run pull API server")
	}

	runQRegistry(app, qRegistry)

	return rnr.Run(app.Context())
}

func runPullAPIServer(
	app runmain.Context,
	dbs []tsdbregistry.ExposedTSDB[float64],
	httpAddr string,
	httpsAddr string,
	token string,
	tls bool,
	certFile string,
	keyFile string,
) error {
	dbNames := lo.Map(
		dbs,
		func(db tsdbregistry.ExposedTSDB[float64], _ int) string {
			return db.Params.Name
		},
	)

	log.Infof("serving exposed time series databases: %+v", dbNames)

	srv, err := apiserver.New(apiserver.Config{
		ScalarDatabases: dbs,
		Token:           token,
	})
	if err != nil {
		return errors.Wrapf(err, "init pull API server")
	}

	if tls {
		tlsServer := &http.Server{Addr: httpsAddr, Handler: srv}
		app.Go("pull-api-https-server", func() error {
			log.Infof("starting HTTPS pull API server at '%v'", httpsAddr)
			err := tlsServer.ListenAndServeTLS(certFile, keyFile)
			return errors.Wrap(err, "pull API HTTPS server serve")
		})
		app.Go("stop-pull-api-https-server-on-shutdown", func() error {
			<-app.Context().Done()
			return tlsServer.Close()
		})
	}

	plainServer := &http.Server{Addr: httpAddr, Handler: srv}
	app.Go("pull-api-http-server", func() error {
		log.Infof("starting HTTP pull API server at '%v'", httpAddr)
		err := plainServer.ListenAndServe()
		return errors.Wrap(err, "pull API HTTP server serve")
	})
	app.Go("stop-pull-api-http-server-on-shutdown", func() error {
		<-app.Context().Done()
		return plainServer.Close()
	})

	return nil
}

func runQRegistry[T any](app runmain.Context, qRegistry *qregistry.Registry[T]) {
	app.Go("qregistry", func() error {
		return qRegistry.Run(app.Context())
	})

	app.Go("qregistry-stats", func() error {
		return timers.TickWithContext(
			app.Context(),
			1*time.Minute,
			true,
			func(time.Time) error {
				qRegistry.LogStats()

				return nil
			},
		)
	})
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
