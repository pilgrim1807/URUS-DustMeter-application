package wrapper

import (
	"path/filepath"

	"github.com/pkg/errors"

	"urus.city/projects/hardware/common/yamlconfig"
	"urus.city/projects/hardware/vpn/openconnect"
)

// Config is the configuration for the openconnect vpn client wrapper.
type Config struct {
	// Protocol the protocol that should be used by the client.
	// Required.
	Protocol string `yaml:"protocol"`
	// Server the url of the vpn server.
	// Required.
	Server string `yaml:"server"`
	// User the username to authenticate to server.
	// Optional.
	User string `yaml:"user"`
	// Password the user's password.
	// Optional.
	Password string `yaml:"password"`
	// AuthGroup the name of authentication group that must be selected.
	// Optional.
	AuthGroup string `yaml:"auth_group"`
	// FormEntries the list of the authentication form responses formated as FORM:OPT=VALUE.
	// Optional.
	FormEntries []string `yaml:"form_entries"`
	// SSLCertificate the filename of the SSL client certificate.
	// Optional.
	SSLCertificate string `yaml:"ssl_certificate"`
	// SSLKey the filename of the SSL privite key.
	// Optional.
	SSLKey string `yaml:"ssl_key"`
	// UserGroup the URL path of the initial HTTPS connection to the server.
	// With some protocols, this path may function as a login group or realm,
	// hence the naming of this option.
	// Optional.
	UserGroup string `yaml:"user_group"`
	// ServerFingerprint the fingerprint of the server's certificate.
	// Optional.
	ServerFingerprint string `yaml:"server_fingerprint"`
	// NoCertCheck do not require server SSL certificate to be valid.
	NoCertCheck bool `yaml:"no_cert_check"`
	// NoSystemTrust disable default system certificate authorities.
	// Optional.
	NoSystemTrust bool `yaml:"no_system_trust"`
	// CAFile the filename of the server's CA certificate.
	// Optional.
	CAFile string `yaml:"ca_file"`
	// ProxyURL the URL of a proxy server.
	// Optional.
	ProxyURL string `yaml:"proxy_url"`
	// ProxyAuthMethods the methods for HTTP authentication to a proxy.
	// By default, only Negotiate, NTLM and Digest authentication are enabled.
	// Basic authentication is also supported but because it is insecure it must be explicitly enabled.
	// The argument is a list of methods to be enabled.
	// Note that the order does not matter: OpenConnect will use Negotiate, NTLM, Digest and Basic
	// authentication in that order, if each is enabled, regardless of the order specified in the
	// METHODS string.
	// Optional.
	ProxyAuthMethods []string `yaml:"proxy_auth_methods"`
	// ReconnectTimeut the connection retry timeout in seconds.
	// Optional.
	ReconnectTimeout int `yaml:"reconnect_timeout"`
}

// Validate validates config.
func (c Config) Validate() error {
	return nil
}

// FromYAMLFile loads and parses openconnect wrapper config and returns
// openconnect.Config which can be used as is to run the client.
func FromYAMLFile(filename string) (openconnect.Config, error) {
	wcfg, err := yamlconfig.FromYAMLFile[Config](filename)
	if err != nil {
		return openconnect.Config{}, errors.Wrap(err, "parse yaml file")
	}

	configPath := filepath.Dir(filename)

	cfg := openconnect.NewConfig()
	cfg.Protocol = wcfg.Protocol
	cfg.Server = wcfg.Server
	cfg.User = wcfg.User
	cfg.Password = wcfg.Password
	cfg.AuthGroup = wcfg.AuthGroup
	cfg.FormEntries = wcfg.FormEntries
	cfg.CAFile = confpath(configPath, wcfg.CAFile)
	cfg.SSLCertificate = confpath(configPath, wcfg.SSLCertificate)
	cfg.SSLKey = confpath(configPath, wcfg.SSLKey)
	cfg.UserGroup = wcfg.UserGroup
	cfg.ServerFingerprint = wcfg.ServerFingerprint
	cfg.NoCertCheck = wcfg.NoCertCheck
	cfg.NoSystemTrust = wcfg.NoSystemTrust
	cfg.ProxyURL = wcfg.ProxyURL
	cfg.ProxyAuthMethods = wcfg.ProxyAuthMethods
	cfg.ReconnectTimeout = wcfg.ReconnectTimeout

	err = cfg.Validate()
	if err != nil {
		return openconnect.Config{}, errors.Wrap(err, "invalid config")
	}

	return cfg, nil
}

func confpath(basedir, filename string) string {
	if filename == "" {
		return ""
	}

	return filepath.Join(basedir, filename)
}
