package gsm

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/go/types/paramsmap"
	vtu "urus.city/projects/hardware/common/go/validationx/test_utils"
	"urus.city/projects/hardware/common/adapters/serial"
)

func TestValidate(t *testing.T) {
	vtu.RunValidationTests(t, []vtu.TestCase{
		{
			Name: "empty config",
			In:   &configureGSMModemOptions{},
			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("apn", "validation_required"),
		},
		{
			Name: "valid config",
			In: &configureGSMModemOptions{
				APN: "internet",
			},
		},
	})
}

func TestOK(t *testing.T) {
	r := require.New(t)
	ctx := context.Background()

	portM := serial.NewMock()
	txM := serial.NewTransactionReadWriterMock()

	req := []byte("AT+CGDCONT=1,\"IP\",\"fixedip.msk\"\r\n")

	portM.On("Transaction").Return(txM).Once()
	txM.On("Write", req).Return(nil).Once()
	txM.On("Read").Return([]byte("AT+CGDCONT=1,\"IP\",\"fixedip.msk\"\r\n"), nil).Once()
	txM.On("Read").Return([]byte("OK\r\n"), nil).Once()

	opts := paramsmap.ParamsMap{
		"apn": "fixedip.msk",
	}

	ff := NewConfiguireGSMModemActionFactory(portM)
	action, err := ff("modem", opts)
	r.NoError(err)

	err = action.Execute(ctx)
	r.NoError(err)
}

func TestInvalidResponse(t *testing.T) {
	r := require.New(t)
	ctx := context.Background()

	portM := serial.NewMock()
	txM := serial.NewTransactionReadWriterMock()

	req := []byte("AT+CGDCONT=1,\"IP\",\"fixedip.msk\"\r\n")

	portM.On("Transaction").Return(txM).Once()
	txM.On("Write", req).Return(nil).Once()
	txM.On("Read").Return([]byte("AT+CGDCONT=1,\"IP\",\"fixedip.msk\"\r\n"), nil).Once()
	txM.On("Read").Return([]byte("ERROR\r\n"), nil).Once()

	opts := paramsmap.ParamsMap{
		"apn": "fixedip.msk",
	}

	ff := NewConfiguireGSMModemActionFactory(portM)
	action, err := ff("modem", opts)
	r.NoError(err)

	err = action.Execute(ctx)
	r.ErrorContains(err, "invalid response")
}
