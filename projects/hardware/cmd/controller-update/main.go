package main

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/binary"
	"encoding/pem"
	"flag"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"

	"urus.city/projects/hardware/common/go/exec"
	"urus.city/projects/ecomon2/common/systemd"
	"urus.city/projects/ecomon2/on_premise/updates/manager/mount"
	logindCli "urus.city/projects/ecomon2/on_premise/utils/systemd/logind"
	"urus.city/projects/hardware/common/adapters/serial"
	"urus.city/projects/hardware/controller/pkg"
	"urus.city/projects/hardware/controller/updater/actions"
	"urus.city/projects/hardware/controller/updater/actions/controller"
	"urus.city/projects/hardware/controller/updater/actions/gsm"
	"urus.city/projects/hardware/controller/updater/actions/logind"
	"urus.city/projects/hardware/controller/updater/actions/network"
	"urus.city/projects/hardware/controller/updater/actions/openconnect"
	ovpnActions "urus.city/projects/hardware/controller/updater/actions/openvpn"
	systemdActions "urus.city/projects/hardware/controller/updater/actions/systemd"
	"urus.city/projects/hardware/controller/updater/actions/tlscert"
	"urus.city/projects/hardware/controller/updater/actions/update"
	"urus.city/projects/hardware/controller/updater/parser"
	"urus.city/projects/hardware/controller/updater/svc"
	"urus.city/projects/hardware/vpn/openvpn"
	"urus.city/projects/hardware/wirenboard"
	"urus.city/projects/hardware/wirenboard/buzzer"
	"urus.city/projects/hardware/wirenboard/gpio"
)

// Application name
var Application = "controller-update"

// Version variable to be set via linker
var Version = "Development build(no stamp specified)"

const (
	buzzerTree      = "/proc/device-tree/wirenboard/pwm-buzzer"
	buzzerDevice    = "/sys/class/pwm/pwmchip0"
	buzzSuccessFreq = 4000
	buzzFailureFreq = 1000
)

func main() {
	var device, pkeyPath, modemPort string

	flag.StringVar(&device, "device", "", "path to device with configs")
	flag.StringVar(&pkeyPath, "pkey", "", "public key for signature checking")
	flag.StringVar(&modemPort, "modem-port", "/dev/ttyUSB1", "serial port of the gsm modem")
	flag.Parse()

	err := run(device, pkeyPath, modemPort)
	if err != nil {
		panicExit(err)
	}

	successExit()
}

func run(device string, keypath string, modemPort string) error {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM)
	defer cancel()

	hostname, err := os.Hostname()
	if err != nil {
		return errors.Wrap(err, "failed to get hostname")
	}

	keydata, err := os.ReadFile(keypath)
	if err != nil {
		return errors.Wrap(err, "failed to read public key")
	}

	block, _ := pem.Decode(keydata)
	if block == nil {
		return errors.New("PEM blob not found in public key")
	}

	pkey, err := x509.ParsePKCS1PublicKey(block.Bytes)
	if err != nil {
		return errors.Wrap(err, "failed to parse public key")
	}

	logindClient, err := logindCli.NewLogindClient()
	if err != nil {
		return errors.Wrap(err, "failed to create logind client")
	}
	defer logindClient.Close()

	systemdClient := systemd.NewClient()
	err = systemdClient.Open(ctx)
	if err != nil {
		return errors.Wrap(err, "systemd connection failed")
	}
	defer systemdClient.Close()

	mnt := mount.New()

	partition := filepath.Join("/", device)
	mountPoint, err := mnt.TempMount(context.Background(), partition, "vfat")
	if err != nil {
		return errors.Wrapf(err, "failed to mount partition %s", partition)
	}
	defer func() {
		err := mnt.Unmount(context.Background(), mountPoint)
		if err != nil {
			log.Errorf("failed to unmount %s: %s", mountPoint, err)
		}
	}()

	if _, err := os.Stat(filepath.Join(mountPoint, hostname, "config.yaml")); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			log.Println("config not found, nothing to do here")
			return nil
		}
		return errors.Wrap(err, "failed to access config file")
	}

	controller, err := wirenboard.New()
	if err != nil {
		return errors.Wrap(err, "failed to create controller")
	}

	btnPin, err := controller.FWButton()
	if err != nil {
		return errors.Wrap(err, "failed to get firmware update button pin number")
	}

	fwBtn, err := controller.GPIOEventHandler(ctx, gpio.NewProvider(), btnPin)
	if err != nil {
		return errors.Wrap(err, "failed to create event handler for firmware update button")
	}

	modem, err := serial.New(serial.Config{
		PortName:   modemPort,
		BaudRate:   serial.BaudRate115200,
		DataBits:   serial.DataBits8,
		StopBits:   serial.StopBits1,
		ParityMode: serial.ParityModeNone,
	})
	if err != nil {
		return errors.Wrap(err, "failed to create serial port for gsm modem")
	}

	service := svc.New(
		filepath.Join(mountPoint, hostname, "config.yaml"),
		initParser(logindClient, systemdClient, filepath.Join(mountPoint, hostname), pkey, modem),
		fwBtn,
	)

	return errors.Wrap(service.Run(ctx), "update failed")
}

func initParser(logindClient logindCli.LogindClient, systemdClient systemd.Client, srcDir string, pkey *rsa.PublicKey, modemPort serial.Serial) *parser.Parser {
	factories := map[string]actions.ActionFactoryFn{
		"reboot":               logind.NewRebootActionFactory(logindClient),
		"network":              network.NewConfigureNetworkActionFactory("/etc/systemd/network"),
		"enable_service":       systemdActions.NewEnableUnitAction(systemdClient),
		"disable_service":      systemdActions.NewDisableUnitAction(systemdClient),
		"restart_service":      systemdActions.NewRestartServiceActionFactory(systemdClient),
		"systemd_reload":       systemdActions.NewReloadActionFactory(systemdClient),
		"install_update":       update.NewUpdateActionFactory(srcDir, "/var/updates", pkg.NewSignatureValidator(pkey), exec.NewCommand),
		"openvpn":              ovpnActions.NewConfigureOpenVPNActionFactory(srcDir, openvpn.NewClient, "/etc/openvpn/client.conf", 5555),
		"openconnect":          openconnect.NewConfigureOpenConnectVPNActionFactory(srcDir, "/etc/openconnect/openconnect.yaml"),
		"pull_api_certificate": tlscert.NewInstallTLSCertificateActionFactory("/etc/ecomon2/api-server.crt", "/etc/ecomon2/api-server.key"),
		"controller_config":    controller.NewInstallConfigActionFactory(srcDir, "/etc/controller.yaml"),
		"modem":                gsm.NewConfiguireGSMModemActionFactory(modemPort),
	}

	return parser.New(factories)
}

func panicExit(err error) {
	buzz(buzzFailureFreq, 1500*time.Millisecond)
	panic(err)
}

func successExit() {
	buzz(buzzSuccessFreq, 500*time.Millisecond)
	os.Exit(0)
}

func buzz(freq int, duration time.Duration) {
	port, err := getBuzzerPort()
	if err != nil {
		log.Println(err)
		return
	}

	buzz := buzzer.New(buzzerDevice, port)
	if err := buzz.Buzz(freq, duration); err != nil {
		log.Println(err)
	}
}

func getBuzzerPort() (int32, error) {
	fd, err := os.Open(buzzerTree)
	if err != nil {
		return 0, errors.Wrap(err, "failed to open device tree file for buzzer")
	}
	defer fd.Close()

	var port int32
	err = binary.Read(fd, binary.BigEndian, &port)
	if err != nil {
		return 0, errors.Wrap(err, "failed to read buzzer port number from device tree")
	}

	return port, nil
}
