package main

import (
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"io"
	"net"
	"os"

	"github.com/pkg/errors"
	"github.com/samber/lo"
	log "github.com/sirupsen/logrus"

	"urus.city/projects/hardware/common/go/runmain"
	"urus.city/projects/hardware/cmd/device-proxy/config"
	"urus.city/projects/hardware/deviceproxy/api/v1/server"
	dpConfig "urus.city/projects/hardware/deviceproxy/config"
	"urus.city/projects/hardware/deviceproxy/service"
	engineConfig "urus.city/projects/hardware/engine/config"
	gpioParser "urus.city/projects/hardware/engine/ext/config/gpio/parser"
	spParser "urus.city/projects/hardware/engine/ext/config/serial/parser"
	"urus.city/projects/hardware/engine/ext/config/source"
	"urus.city/projects/hardware/sensors/w1"
)

const (
	defaultConfigPath = "/etc/ecomon2/device-proxy.yaml"
	defaultLogLevel   = "debug"
	defaultGRPCAddr   = "127.0.0.1:9999"
)

// Application name
var Application = "device-proxy"

// Version variable to be set via linker
var Version = "Development build(no stamp specified)"

func main() {
	var config string
	var logLevel string
	var grpcAddr string

	flag.StringVar(&config, "config", defaultConfigPath, "device-proxy configuration file")
	flag.StringVar(&logLevel, "loglevel", defaultLogLevel, "log level")
	flag.StringVar(&grpcAddr, "grpc-addr", defaultGRPCAddr, "addres and port to listen for grpc requests")
	flag.Parse()

	log.Infof("running application: %s=%s ...", Application, Version)

	runmain.NewAppBuilder(Application, Version).
		SetLogLevel(logLevel).
		Run(func(app runmain.Context) error {
			return worker(app, config, grpcAddr)
		})
}

func worker(app runmain.Context, configPath string, grpcSrvAddr string) error {
	cfg, err := config.FromYAML(configPath)
	if err != nil {
		return errors.Wrapf(err, "parse config")
	}

	configHash, err := calculateConfigHash(configPath)
	if err != nil {
		return errors.Wrap(err, "calculate config hash")
	}

	log.Infof("config hash: %v", configHash)

	serialParser := spParser.NewParser()
	portmap, err := serialParser.ParseYAMLFromNode(cfg.PortsConfig)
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

	sfact := source.NewPollableSourceFactory(portmap, source.NewSerialSourceFactory(), gpio, thermometers)

	deviceParser := dpConfig.NewParser(sfact)

	devices, err := deviceParser.ParseYAMLFromNode(cfg.ProxyConfig)
	if err != nil {
		log.Error(engineConfig.FormatError(err, configPath, 1))
		return err
	}

	svc := service.New(devices, func() string {
		return configHash
	})
	srv := server.New(svc)
	defer srv.GracefulStop()

	app.Go("grpc server", func() error {
		log.Infof("starting GRPC server at %v", grpcSrvAddr)

		l, err := net.Listen("tcp", grpcSrvAddr)
		if err != nil {
			return errors.Wrap(err, "failed to open grpc listener")
		}

		return errors.Wrap(srv.Serve(l), "grpc server stopped with error")
	})

	<-app.Context().Done()

	return nil
}

func calculateConfigHash(filename string) (string, error) {
	fd, err := os.Open(filename)
	if err != nil {
		return "", errors.Wrapf(err, "failed to open %s", filename)
	}
	defer fd.Close()

	hasher := sha256.New()
	_, err = io.Copy(hasher, fd)
	if err != nil {
		return "", errors.Wrapf(err, "copy file to hasher")
	}

	return hex.EncodeToString(hasher.Sum(nil)), nil
}
