package systemd

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type unitOptions struct {
	Name string `mapstructure:"name"`
}

func (o *unitOptions) Validate() error {
	return validation.ValidateStruct(
		o,
		validation.Field(&o.Name, validation.Required),
	)
}
