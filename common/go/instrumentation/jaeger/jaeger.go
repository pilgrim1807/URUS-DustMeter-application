package jaeger

import (
	"contrib.go.opencensus.io/exporter/jaeger"
	"go.opencensus.io/examples/exporter"
	"go.opencensus.io/stats/view"
	"go.opencensus.io/trace"
)

// ExporterOptions implements configuration for exporter
type ExporterOptions struct {
	ApplicationName string
	Endpoint        string
	AgentEndpoint   string
}

// SetupJaegerExporter sets up jaeger exporter
func SetupJaegerExporter(cfg ExporterOptions) error {
	trace.ApplyConfig(trace.Config{DefaultSampler: trace.AlwaysSample()})

	je, err := jaeger.NewExporter(jaeger.Options{
		AgentEndpoint:     cfg.AgentEndpoint,
		CollectorEndpoint: cfg.Endpoint + "/api/traces",
		ServiceName:       cfg.ApplicationName,
	})
	if err == nil {
		trace.RegisterExporter(je)
	}

	return err
}

// DisableTracing sets noop tracer
func DisableTracing() {
	trace.ApplyConfig(trace.Config{DefaultSampler: trace.NeverSample()})
}

// EnableDebug enables jaeger debug with PrintExporter
// Which simply prints spans to app's output
func EnableDebug() {
	exporter := &exporter.PrintExporter{}
	view.RegisterExporter(exporter)

	trace.ApplyConfig(trace.Config{DefaultSampler: trace.AlwaysSample()})
	trace.RegisterExporter(exporter)
}
