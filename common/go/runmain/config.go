package runmain

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"

	"urus.city/common/go/validationx"

	instCfg "urus.city/common/go/instrumentation/config"
)

// DebugConfig ...
type DebugConfig interface {
	GetLogLevel() string
	GetInstrumentationParams() instCfg.InstrumentationParams
	GetDebugSrvHTTPAddr() string
}

// Validator ...
type Validator interface {
	Validate() error
}

// ApplicationConfig ...
type ApplicationConfig interface {
	DebugConfig
	Validator
}

// DebugOptions ...
type DebugOptions struct {
	instCfg.InstrumentationParams

	LogLevel         string `envconfig:"LOG_LEVEL" required:"true" json:"LOG_LEVEL"`
	DebugSrvHTTPAddr string `envconfig:"DEBUGSRV_HTTPADDR" default:":8081" json:"DEBUGSRV_HTTPADDR"`
}

// GetLogLevel ...
func (c DebugOptions) GetLogLevel() string {
	return c.LogLevel
}

// GetInstrumentationParams ...
func (c DebugOptions) GetInstrumentationParams() instCfg.InstrumentationParams {
	return c.InstrumentationParams
}

// GetDebugSrvHTTPAddr ...
func (c DebugOptions) GetDebugSrvHTTPAddr() string {
	return c.DebugSrvHTTPAddr
}

// Validate ...
func (c DebugOptions) Validate() error {
	return validation.ValidateStruct(
		&c,
		validation.Field(
			&c.LogLevel,
			validation.Required,
			validationx.StringIn(false,
				"debug",
				"error",
				"fatal",
				"info",
				"panic",
				"trace",
				"warn",
			),
		),
	)
}
