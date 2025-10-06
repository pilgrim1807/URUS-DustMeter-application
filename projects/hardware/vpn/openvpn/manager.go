package openvpn

import (
	"context"
	"fmt"
	"net"
	"strings"
	"syscall"
	"time"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"
)

// These are the OpenVPN states:
//
// CONNECTING    -- OpenVPN's initial state.
// WAIT          -- (Client only) Waiting for initial response	from server.
// AUTH          -- (Client only) Authenticating with server.
// GET_CONFIG    -- (Client only) Downloading configuration options	from server.
// ASSIGN_IP     -- Assigning IP address to virtual network interface.
// ADD_ROUTES    -- Adding routes to system.
// CONNECTED     -- Initialization Sequence Completed.
// RECONNECTING  -- A restart has occurred.
// EXITING       -- A graceful exit is in progress.
// RESOLVE       -- (Client only) DNS lookup.
// TCP_CONNECT   -- (Client only) Connecting to TCP server.
// AUTH_PENDING  -- (Client only) Authentication pending.
const (
	Connecting   = "CONNECTING"
	Wait         = "WAIT"
	Auth         = "AUTH"
	GetConfig    = "GET_CONFIG"
	AssignIP     = "ASSIGN_IP"
	AddRoutes    = "ADD_ROUTES"
	Connected    = "CONNECTED"
	Reconnecting = "RECONNECTING"
	Exiting      = "EXITING"
	Resolve      = "RESOLVE"
	TCPConnect   = "TCP_CONNECT"
	AuthPending  = "AUTH_PENDING"
	//
	Undetermined = ""
)

// Manager provides access to OpenVPN management interface.
// For now only supported command is `state`. It returns current connection state.
type Manager interface {
	// State returns current OpenVPN connection state.
	State(ctx context.Context) (string, error)
	// Close closes connection to OpenVPN management interface.
	Close() error
}

type manager struct {
	conn net.Conn
}

var _ Manager = (*manager)(nil)

func newManager(addr string) (Manager, error) {
	conn, err := newManagerConnection(addr)
	if err != nil {
		return nil, errors.Wrap(err, "connection to openvpn manager failed")
	}

	// OpenVPN expects that we read info message before accepting commands
	// even if we don't need one. So here it is.
	buf := make([]byte, 256)
	n, err := conn.Read(buf)
	if err != nil {
		return nil, errors.Wrap(err, "failed to read info message")
	}
	// Log it for debug just in case.

	log.WithFields(log.Fields{
		"source": "openvpn",
	}).Debugf("client info: %s", string(buf[n]))

	return &manager{
		conn: conn,
	}, nil
}

func newManagerConnection(addr string) (net.Conn, error) {
	timeout := time.After(5 * time.Second)

	for {
		select {
		case <-timeout:
			return nil, errors.New("connection timeout")
		default:
			conn, err := net.Dial("tcp", addr)
			if err != nil {
				// socket not ready yet so we wait.
				if errors.Is(err, syscall.ECONNREFUSED) {
					time.Sleep(100 * time.Millisecond)
					continue
				}
				return nil, errors.Wrap(err, "openvpn management interface connection failed")
			}

			return conn, nil
		}
	}
}

func (mgr *manager) State(ctx context.Context) (string, error) {
	_, err := mgr.conn.Write([]byte("state\n"))
	if err != nil {
		return Undetermined, errors.Wrap(err, "failed to send `state` command")
	}

	buf := make([]byte, 256)
	n, err := mgr.conn.Read(buf)
	if err != nil {
		return Undetermined, errors.Wrap(err, "failed to read from management connection")
	}

	log.WithFields(log.Fields{
		"source":  "openvpn",
		"request": "state",
	}).Debugf("response: %s", string(buf[n]))

	lines := strings.Split(string(buf[:n]), "\r\n")

	if len(lines) != 3 {
		// somehow we got not what we ask.
		return Undetermined, errors.New("invalid lines from openvpn client")
	}

	if lines[1] != "END" {
		return Undetermined, fmt.Errorf("invalid answer from openvpn client")
	}

	parts := strings.Split(lines[0], ",")
	if len(parts) != 8 {
		return Undetermined, fmt.Errorf("invalid state data format")
	}

	return parts[1], nil
}

func (mgr *manager) Close() error {
	return mgr.conn.Close()
}
