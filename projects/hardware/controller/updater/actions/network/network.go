package network

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/asaskevich/govalidator"
	"github.com/coreos/go-systemd/v22/unit"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
	"github.com/pkg/errors"

	"urus.city/projects/hardware/common/go/types/paramsmap"
	"urus.city/projects/hardware/controller/updater/actions"
)

var _ actions.Action = (*configureNetworkAction)(nil)

// ErrCIDR is the error that returns in case of an invalid CIDR.
var ErrCIDR = validation.NewError("validation_invalid_cidr", "must be a valid subnet in CIDR notation")

// IsCIDR validates if a string is a valid subnet in CIDR notation
var IsCIDR = validation.NewStringRuleWithError(govalidator.IsCIDR, ErrCIDR)

type configureNetworkOptions struct {
	Interface string   `mapstructure:"interface"`
	Address   []string `mapstructure:"address"`
	Gateway   string   `mapstructure:"gateway"`
	DNS       []string `mapstructure:"dns"`
	DHCP      bool     `mapstructure:"dhcp"`
	Unit      string   `mapstructure:"unit"`
}

// Validate validates configuration for network interface
func (o *configureNetworkOptions) Validate() error {
	return validation.ValidateStruct(o,
		validation.Field(&o.Interface, validation.Required),
		validation.Field(&o.Address, validation.When(!o.DHCP, validation.Required, validation.Each(IsCIDR))),
		validation.Field(&o.Gateway, validation.When(!validation.IsEmpty(o.Gateway), is.IP)),
		validation.Field(&o.DNS, validation.When(!validation.IsEmpty(o.DNS), validation.Each(is.IP))),
		validation.Field(&o.Unit, validation.Required),
	)
}

type configureNetworkAction struct {
	name      string
	unitsPath string
	options   configureNetworkOptions
}

// Name returns action short name
func (a *configureNetworkAction) Name() string {
	return a.name
}

// Description returns action description
func (a *configureNetworkAction) Description() string {
	return fmt.Sprintf("%s: configure %s", a.name, a.options.Interface)
}

// Execute generates network configuration unit for systemd-networkd
func (a *configureNetworkAction) Execute(ctx context.Context) error {
	options := []*unit.UnitOption{
		unit.NewUnitOption("Match", "Name", a.options.Interface),
	}

	if a.options.DHCP {
		options = append(options, unit.NewUnitOption("Network", "DHCP", "yes"))
	} else {
		options = append(options, a.optionsList("Network", "Address", a.options.Address)...)
		options = append(options, a.optionsList("Network", "DNS", a.options.DNS)...)
		options = append(options, unit.NewUnitOption("Network", "Gateway", a.options.Gateway))
	}

	serializer := unit.Serialize(options)

	filename := filepath.Join(a.unitsPath, a.options.Unit)

	unitFile, err := os.Create(filename)
	if err != nil {
		return errors.Wrapf(err, "failed to create unit file `%s`", filename)
	}
	defer unitFile.Close()

	_, err = io.Copy(unitFile, serializer)
	if err != nil {
		return errors.Wrap(err, "failed to write unit file")
	}

	return nil
}

func (a *configureNetworkAction) optionsList(section, name string, values []string) []*unit.UnitOption {
	opts := make([]*unit.UnitOption, 0, len(values))

	for _, v := range values {
		opts = append(opts, unit.NewUnitOption(section, name, v))
	}

	return opts
}

// NewConfigureNetworkActionFactory returns factory function to instantiate network configuration actions
func NewConfigureNetworkActionFactory(unitsPath string) actions.ActionFactoryFn {
	return func(name string, options paramsmap.ParamsMap) (actions.Action, error) {
		action := &configureNetworkAction{
			name:      name,
			unitsPath: unitsPath,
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
