package openconnect

import (
	"sort"
	"strconv"
	"strings"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/mitchellh/mapstructure"
	"github.com/pkg/errors"
	"golang.org/x/exp/maps"
)

const defaultOpenconnectPath = "/usr/sbin/openconnect"

// Supported VPN protocols.
const (
	// AnyConnect is the Cisco AnyConnnect SSL VPN and ocserv protocol.
	AnyConnect = "anyconnect"
	// JuniperNetworkConnect is the Juniper Network Connect protocol.
	JuniperNetworkConnect = "nc"
	// GlobalProtect is the Palo Alto Networks (PAN) GlobalProtect SSL VPN protocol.
	GlobalProtect = "gp"
	// PulseConnect is the Pulse Connect Secure SSL VPN.
	PulseConnect = "pulse"
)

// Config is the configuration for the openconnect vpn client.
type Config struct {
	// Client the path to the openconnect client binary.
	// Required.
	Client string `mapstructure:"client"`
	// Protocol the protocol that should be used by the client.
	// Required.
	Protocol string `mapstructure:"protocol"`
	// Server the url of the vpn server.
	// Required.
	Server string `mapstructure:"server"`
	// User the username to authenticate to server.
	// Optional.
	User string `mapstructure:"user,omitempty"`
	// Password the user's password.
	// Optional.
	Password string `mapstructure:"passwd-on-stdin,omitempty"`
	// AuthGroup the name of authentication group that must be selected.
	// Optional.
	AuthGroup string `mapstructure:"authgroup,omitempty"`
	// FormEntries the list of the authentication form responses formated as FORM:OPT=VALUE.
	// Optional.
	FormEntries []string `mapstructure:"form-entry,omitempty"`
	// SSLCertificate the filename of the SSL client certificate.
	// Optional.
	SSLCertificate string `mapstructure:"certificate,omitempty"`
	// SSLKey the filename of the SSL privite key.
	// Optional.
	SSLKey string `mapstructure:"sslkey,omitempty"`
	// UserGroup the URL path of the initial HTTPS connection to the server.
	// With some protocols, this path may function as a login group or realm,
	// hence the naming of this option.
	// Optional.
	UserGroup string `mapstructure:"usergroup,omitempty"`
	// ServerFingerprint the fingerprint of the server's certificate.
	// Optional.
	ServerFingerprint string `mapstructure:"servercert,omitempty"`
	// NoCertCheck do not require server SSL certificate to be valid.
	NoCertCheck bool `mapstructure:"no-cert-check,omitempty"`
	// NoSystemTrust disable default system certificate authorities.
	// Optional.
	NoSystemTrust bool `mapstructure:"no-system-trust,omitempty"`
	// CAFile the filename of the server's CA certificate.
	// Optional.
	CAFile string `mapstructure:"cafile,omitempty"`
	// ProxyURL the URL of a proxy server.
	// Optional.
	ProxyURL string `mapstructure:"proxy,omitempty"`
	// ProxyAuthMethods the methods for HTTP authentication to a proxy.
	// By default, only Negotiate, NTLM and Digest authentication are enabled.
	// Basic authentication is also supported but because it is insecure it must be explicitly enabled.
	// The argument is a list of methods to be enabled.
	// Note that the order does not matter: OpenConnect will use Negotiate, NTLM, Digest and Basic
	// authentication in that order, if each is enabled, regardless of the order specified in the
	// METHODS string.
	// Optional.
	ProxyAuthMethods []string `mapstructure:"proxy-auth,omitempty"`
	// ReconnectTimeut the connection retry timeout in seconds.
	// Optional.
	ReconnectTimeout int `mapstructure:"reconnect-timeout,omitempty"`
}

// NewConfig creates new Config with preconfigured client binary path set
// to /usr/sbin/openconnect and default protocol Cisco Any Connect.
// This is the same defaults as used by command line client.
func NewConfig() Config {
	return Config{
		Client:   defaultOpenconnectPath,
		Protocol: AnyConnect,
	}
}

// Validate ...
func (c *Config) Validate() error {
	return validation.ValidateStruct(c,
		validation.Field(&c.Client, validation.Required),
		validation.Field(&c.Protocol,
			validation.Required,
			validation.In(
				AnyConnect,
				JuniperNetworkConnect,
				GlobalProtect,
				PulseConnect,
			),
		),
		validation.Field(&c.Server, validation.Required),
	)
}

// CommandLineArgs returns list of command line arguments suitable
// to pass to *exec.Cmd when running the client using the config.
func (c *Config) CommandLineArgs() ([]string, error) {
	err := c.Validate()
	if err != nil {
		return nil, errors.Wrap(err, "invalid config")
	}

	mapped := make(map[string]any)
	err = mapstructure.Decode(c, &mapped)
	if err != nil {
		return nil, err
	}

	args := []string{
		"--non-inter",
	}

	keys := maps.Keys(mapped)
	sort.Strings(keys)

	for _, key := range keys {
		switch key {
		// server must be last argument and as simple value without any prefix
		// and client is not an argument but a binary name so we skip it here.
		case "server", "client":
		case "form-entry":
			for _, entry := range mapped[key].([]string) {
				args = append(args, "--"+key, entry)
			}
		case "proxy-auth":
			methods := strings.Join(mapped[key].([]string), ",")
			args = append(args, "--"+key, methods)
		case "reconnect-timeout":
			args = append(args, "--"+key, strconv.Itoa(mapped[key].(int)))
		case "no-cert-check", "no-system-trust", "passwd-on-stdin":
			args = append(args, "--"+key)
		default:
			args = append(args, "--"+key, mapped[key].(string))
		}
	}

	args = append(args, mapped["server"].(string))

	return args, nil
}
