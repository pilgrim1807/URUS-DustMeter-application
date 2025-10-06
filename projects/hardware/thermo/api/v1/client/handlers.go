package client

import (
	"context"

	"github.com/pkg/errors"
	"google.golang.org/protobuf/types/known/emptypb"
)

// IsHeaterEnabled retrieves the current state of a heater switch.
func (c *Client) IsHeaterEnabled(ctx context.Context) (bool, error) {
	resp, err := c.client.GetHeaterState(ctx, &emptypb.Empty{})
	if err != nil {
		return false, errors.Wrap(err, "get heater state")
	}

	return resp.Enabled, nil
}
