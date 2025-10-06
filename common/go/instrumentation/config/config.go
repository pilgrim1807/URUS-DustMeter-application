package config

// InstrumentationParams type
type InstrumentationParams struct {
	JaegerEndpoint string `envconfig:"jaeger_endpoint" default:"http://jaeger-collector:14268"`
	JaegerEnabled  bool   `envconfig:"jaeger_enabled" default:"true"`
}
