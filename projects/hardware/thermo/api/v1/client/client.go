package client

import (
	"context"
	"net"

	"github.com/pkg/errors"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"urus.city/projects/hardware/thermo/api/v1/pb"
)

type dialerFn = func(context.Context, string) (net.Conn, error)

// Client is a GRPC client to communicate with thermo service.
type Client struct {
	client pb.ThermoServiceClient
	conn   *grpc.ClientConn
}

// New creates a new thermo client.
func New(ctx context.Context, dialTarget string) (*Client, error) {
	return newWithDealer(ctx, dialTarget, nil)
}

func newWithDealer(ctx context.Context, dialTarget string, dialer dialerFn) (*Client, error) {
	dialOptions := []grpc.DialOption{
		// NB: only insecure connectin supported at the moment.
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}

	if dialer != nil {
		dialOptions = append(dialOptions, grpc.WithContextDialer(dialer))
	}

	conn, err := grpc.DialContext(ctx, dialTarget, dialOptions...)
	if err != nil {
		return nil, errors.Wrap(err, "grpc dial")
	}

	return &Client{
		client: pb.NewThermoServiceClient(conn),
		conn:   conn,
	}, nil
}

// Close closes the grpc client connection.
func (c *Client) Close() error {
	return c.conn.Close()
}
