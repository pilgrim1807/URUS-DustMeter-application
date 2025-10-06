package thingenix

import (
	"context"
	"testing"

	"github.com/pkg/errors"
	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/adapters/serial"
)

func TestRequestData(t *testing.T) {
	r := require.New(t)
	ctx := context.Background()

	portM := serial.NewMock()
	defer portM.AssertExpectations(t)

	txM := serial.NewTransactionReadWriterMock()
	defer txM.AssertExpectations(t)

	portM.On("Transaction").Return(txM, nil)
	sensor := New(portM)
	err := sensor.RequestData(ctx, func(ctx context.Context, tx Transaction) error {
		r.NotNil(tx)
		return nil
	})
	r.NoError(err)

	err = sensor.RequestData(ctx, func(ctx context.Context, tx Transaction) error {
		return errors.New("failure")
	})
	r.ErrorContains(err, "failure")
}
