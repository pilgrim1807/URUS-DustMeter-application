package gsm

import (
	"context"
	"fmt"
	"io"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"

	"urus.city/projects/hardware/common/go/types/paramsmap"
	"urus.city/projects/hardware/common/adapters/at"
	"urus.city/projects/hardware/common/adapters/serial"
	"urus.city/projects/hardware/controller/updater/actions"
)

type configureGSMModemOptions struct {
	APN string `json:"apn" mapstructure:"apn"`
}

func (o *configureGSMModemOptions) Validate() error {
	return validation.ValidateStruct(o,
		validation.Field(&o.APN, validation.Required),
	)
}

type configureGSMModemAction struct {
	name    string
	port    serial.Serial
	options configureGSMModemOptions
}

var _ actions.Action = (*configureGSMModemAction)(nil)

// Name returns action short name
func (a *configureGSMModemAction) Name() string {
	return a.name
}

// Description returns action description
func (a *configureGSMModemAction) Description() string {
	return fmt.Sprintf("%s: configure GSM modem", a.name)
}

// Execute configures GSM modem. For now only option available is
// the setting of an APN.
func (a *configureGSMModemAction) Execute(ctx context.Context) error {
	err := a.port.Transaction(ctx, func(tr io.ReadWriter) error {
		log.Infof("%s: settings GSM modem APN to `%s`", a.name, a.options.APN)

		cmd := []byte(fmt.Sprintf("AT+CGDCONT=1,\"IP\",\"%s\"\r\n", a.options.APN))

		ctx, cancel := context.WithTimeout(ctx, 5000*time.Millisecond)
		defer cancel()

		resp, err := SendATCommand(ctx, tr, cmd, len(cmd)+len("OK\r\n"))
		if err != nil {
			return errors.Wrapf(err, "failed to set APN %s", a.options.APN)
		}

		_, err = at.ParseATResponse(cmd, resp)
		return errors.Wrapf(err, "invalid response from modem: %s", string(resp))
	})

	return errors.Wrap(err, "failed to configure modem")
}

// NewConfiguireGSMModemActionFactory returns factory function to instantiate GSM modem configuration action
func NewConfiguireGSMModemActionFactory(port serial.Serial) actions.ActionFactoryFn {
	return func(name string, options paramsmap.ParamsMap) (actions.Action, error) {
		action := &configureGSMModemAction{
			name: name,
			port: port,
		}

		err := options.ToStruct(&action.options)
		if err != nil {
			return nil, errors.Wrap(err, "failed to decode options")
		}

		err = action.options.Validate()
		if err != nil {
			return nil, errors.Wrap(err, "invalid options")
		}

		return action, nil
	}
}
