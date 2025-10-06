package openconnect

import (
	"bufio"
	"context"
	"io"
	"strings"
	"sync"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"

	"urus.city/projects/hardware/common/go/command"
)

// Openconnect client connection states
//
// CONNECTING       -- Opening connection to VPN server.
// CONNECTED 	    -- Established TCP connection to VPN server.
// CONFIGURED 	    -- VPN connection fully established and configured network interfaces.
// AUTH_FAILED      -- Username or password is invalid.
// RECONNECT_FAILED -- Filed to restore connection after unexpected disconnect.
// CONNECT_FAILED   -- Failed to establish TCP connection to VPN server.
const (
	Connecting       = "CONNECTING"
	Connected        = "CONNECTED"
	Configured       = "CONFIGURED"
	AuthFailed       = "AUTH_FAILED"
	ReconnnectFailed = "RECONNECT_FAILED"
	ConnectFailed    = "CONNECT_FAILED"
	//
	Undetermined = ""
)

// Connection represents running instance of the openconnect client.
// It reads openconnect client's stdout and stderr to keep track
// of the current status of connection.
// It is important to call Close when connection is not needed anymore to stop openconnect client process.
type Connection interface {
	// Close closes sends SIGTERM to controlled opepnvpn client to stop it.
	Close() error

	// State sends state command via management interface and
	// returns current connection state.
	State(ctx context.Context) (string, error)

	// Wait blocks and wait until VPN client stops. This may happen if vpn disconnected
	// because of connectivity issues or server problems when client can't reconnect for some reason.
	// There is no need to call Close on the client after calling Wait as it makes sure that
	// all resources associated with running process are freed.
	Wait() error
}

type connection struct {
	cmd      command.Command
	wg       sync.WaitGroup
	stop     chan struct{}
	state    string
	stateMux sync.Mutex
}

type state struct {
	Input string
	State string
}

var _ Connection = (*connection)(nil)

func newConnection(cmd command.Command) Connection {
	conn := &connection{
		cmd:  cmd,
		stop: make(chan struct{}),
	}
	conn.runStderrParser()
	conn.runStdoutParser()

	return conn
}

func (conn *connection) runStderrParser() {
	conn.wg.Add(1)

	go func() {
		defer conn.wg.Done()

		knownStates := []state{
			{
				Input: "Failed to connect",
				State: ConnectFailed,
			},
			{
				Input: "Failed to complete authentication",
				State: AuthFailed,
			},
			{
				Input: "Failed to reconnect to host",
				State: ReconnnectFailed,
			},
		}

		err := conn.parseInput(conn.cmd.Stderr(), knownStates)
		if err != nil {
			log.Errorf("failed to read openconnect stderr: %s", err)
		}
	}()
}

func (conn *connection) runStdoutParser() {
	conn.wg.Add(1)

	go func() {
		defer conn.wg.Done()

		knownStates := []state{
			{
				Input: "Attempting to connect",
				State: Connecting,
			},
			{
				Input: "Connected to",
				State: Connected,
			},
			{
				Input: "Configured as",
				State: Configured,
			},
		}

		err := conn.parseInput(conn.cmd.Stdout(), knownStates)
		if err != nil {
			log.Errorf("failed to read openconnect stdout: %s", err)
		}
	}()
}

func (conn *connection) parseInput(r io.Reader, states []state) error {
	scanner := bufio.NewScanner(r)
	scanner.Split(bufio.ScanLines)

	for scanner.Scan() {
		select {
		case <-conn.stop:
			return nil
		default:
			log.Debugf("openconnect: %s", scanner.Text())

			for _, s := range states {
				if strings.HasPrefix(scanner.Text(), s.Input) {
					log.Println(scanner.Text(), s.State)
					conn.stateMux.Lock()
					conn.state = s.State
					conn.stateMux.Unlock()
				}
			}
		}
	}

	return scanner.Err()
}

func (conn *connection) Close() error {
	close(conn.stop)
	err := conn.cmd.Stop()
	conn.wg.Wait()
	return errors.Wrap(err, "failed to stop openconnect client")
}

func (conn *connection) State(ctx context.Context) (string, error) {
	conn.stateMux.Lock()
	defer conn.stateMux.Unlock()

	return conn.state, nil
}

func (conn *connection) Wait() error {
	return conn.cmd.Wait()
}
