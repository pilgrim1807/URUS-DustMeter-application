package main

import (
	"context"
	"flag"
	"os"
	"os/signal"

	"github.com/pkg/errors"
	"github.com/samber/lo"
	log "github.com/sirupsen/logrus"

	"urus.city/projects/hardware/vpn/openconnect"
	config "urus.city/projects/hardware/vpn/openconnect/wrapper"
)

const defaultConfigPath = "/etc/openconnect/openconnect.yaml"

// Application name
var Application = "openconnect-wrapper"

// Version variable to be set via linker
var Version = "Development build(no stamp specified)"

func main() {
	var (
		conf     string
		loglevel string
	)

	flag.StringVar(&conf, "config", defaultConfigPath, "openconnect wrapper config")
	flag.StringVar(&loglevel, "loglevel", "debug", "log level")
	flag.Parse()

	log.SetLevel(lo.Must(log.ParseLevel(loglevel)))
	log.Infof("running application: %s=%s ...", Application, Version)

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	cfg, err := config.FromYAMLFile(conf)
	if err != nil {
		panic(errors.Wrap(err, "failed to load openconnect wrapper config"))
	}

	client, err := openconnect.NewClient(cfg)
	if err != nil {
		panic(errors.Wrap(err, "failed to create openconnect client"))
	}

	conn, err := client.Connect(ctx)
	if err != nil {
		panic(errors.Wrap(err, "failed to establish vpn connection"))
	}

	err = conn.Wait()
	if err != nil {
		panic(errors.Wrap(err, "openconnect client exited with error"))
	}
}
