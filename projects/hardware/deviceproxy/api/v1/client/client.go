package client

import (
	"context"
	"fmt"
	"net"

	"github.com/pkg/errors"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"urus.city/projects/hardware/deviceproxy/api/v1/pb"
)

// Client is a device proxy service client.
// It communicates with the server via GRPC client.
//
// It reads a special header field supplied by the server with each response,
// which contains the current server config revision. It keeps track of the
// value of this field between requests and compares already seen value with
// every new one. If it sees that convig revision has changed, the client stops
// working and it can't be used anymore (it will return a
// ServerConfigChangedError on an invocation of any of its request methods).
// It also invokes the supplied ServerConfigChangeHandler's OnServerConfigChange
// method to notify the user that this clien't is done and not usable anymore.
//
// This mechanism is supposed to used to notify the client apps that they need
// to refresh their knowledge about the devices managed by the device proxy.
// There might less radical and more elegant ways to achieve this goal, but
// they seem way too complicated for now.
type Client struct {
	client pb.DeviceProxyServiceClient
	conn   *grpc.ClientConn
}

// ServerConfigChangeHandler is a handler which is invoked by the Client when
// a server config revision change is detected by the Client.
type ServerConfigChangeHandler interface {
	OnServerConfigChange(ServerConfigChangeEvent)
}

// ServerConfigChangeHandlerFn ...
type ServerConfigChangeHandlerFn func(ServerConfigChangeEvent)

// OnServerConfigChange ..
func (f ServerConfigChangeHandlerFn) OnServerConfigChange(evt ServerConfigChangeEvent) {
	f(evt)
}

// ServerConfigChangeEvent is passed to the ServerConfigChangeHandler when a
// config change is detected.
type ServerConfigChangeEvent struct {
	// Old is the config revision before the change.
	Old string
	// New is the config revision after the change.
	New string
}

// String ...
func (e ServerConfigChangeEvent) String() string {
	return fmt.Sprintf("old rev: '%v'; new rev: '%v'", e.Old, e.New)
}

type dialerFn = func(context.Context, string) (net.Conn, error)

// New creates a new device proxy client.
// The passed change event handler's OnServerConfigChange is invoked only
// once. After this the client is not usable anymore.
func New(
	ctx context.Context,
	dialTarget string,
	cfgChangeHandler ServerConfigChangeHandler,
) (*Client, error) {
	return new(ctx, dialTarget, nil, cfgChangeHandler)
}

func newWithDialer(
	ctx context.Context,
	dialTarget string,
	dialer dialerFn,
	cfgChangeHandler ServerConfigChangeHandler,
) (*Client, error) {
	return new(ctx, dialTarget, dialer, cfgChangeHandler)
}

func new(
	ctx context.Context,
	dialTarget string,
	dialer dialerFn,
	cfgChangeHandler ServerConfigChangeHandler,
) (*Client, error) {
	dialOptions := []grpc.DialOption{
		// NB: only insecure connectin supported at the moment.
		grpc.WithTransportCredentials(insecure.NewCredentials()),

		grpc.WithChainUnaryInterceptor(
			newConfigRevisionInterceptor(cfgChangeHandler),
		),
	}

	if dialer != nil {
		dialOptions = append(dialOptions, grpc.WithContextDialer(dialer))
	}

	conn, err := grpc.DialContext(ctx, dialTarget, dialOptions...)
	if err != nil {
		return nil, errors.Wrapf(err, "grpc dial")
	}

	return &Client{
		client: pb.NewDeviceProxyServiceClient(conn),
		conn:   conn,
	}, nil
}

// Close is delegated to grpc.ClientConn::Close().
func (c *Client) Close() error {
	return c.conn.Close()
}
