// Package config provides a way to build an engine runner from a YAML
// configuration file.
// Config types are made public solely for documentation purposes so that
// the user could see the expected names of the fields in the config file.
package config

import (
	"fmt"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"gopkg.in/yaml.v3"
)

// Config is the config root.
type Config struct {
	// Timezone offset is used for the proper alignment of time windows.
	TimezoneOffset time.Duration `yaml:"timezone_offset" json:"timezone_offset"`
	// A list of named top-level sources.
	Sources []WYN[SourceConfig] `yaml:"sources" json:"sources"`
	// A list of named top-level processors.
	Processors []WYN[NamedProcessorConfig] `yaml:"processors" json:"processors"`
	// A list of named triggers.
	Triggers []WYN[TriggerConfig] `yaml:"triggers" json:"triggers"`
	// A list of named sinks.
	Sinks []WYN[SinkConfig] `yaml:"sinks" json:"sinks"`
	// Config for location injector.
	LocationInjectorConfig WYN[LocationInjectorConfig] `yaml:"location_injector" json:"location_injector"`
}

// SourceConfig is the named source config.
type SourceConfig struct {
	// Name of the top-level source.
	// Required. Must be unique amongs the sources.
	Name string `yaml:"name" json:"name"`
	// If true, it won't be started automatically. Made for trigger use cases.
	ManualStart bool `yaml:"manual_start" json:"manual_start"`
	// Enum. One of the source kinds known in the context. Used by source factories.
	// Required.
	Kind string `yaml:"kind" json:"kind"`
	// Passed to source factories along with Kind.
	Options yaml.Node `yaml:"options" json:"options"`
}

// Validate ...
func (c SourceConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Name, validation.Required),
		validation.Field(&c.Kind, validation.Required),
	)
}

// NamedProcessorConfig is the named processor config.
type NamedProcessorConfig struct {
	// Name of the top-level processor.
	// Required. Must be unique amongs the processors.
	Name string `yaml:"name" json:"name"`
	// Enum. One of the processor kinds known in the context. Used by processor factories.
	// Required.
	Kind string `yaml:"kind" json:"kind"`
	// Passed to processor factories along with Kind.
	Options yaml.Node `yaml:"options" json:"options"`
}

// Validate ...
func (c NamedProcessorConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Name, validation.Required),
		validation.Field(&c.Kind, validation.Required),
	)
}

// TriggerConfig is the named trigger config.
type TriggerConfig struct {
	// Name of the trigger.
	// Required. Must be unique amongs the triggers.
	Name string `yaml:"name" json:"name"`
	// A list of channels any data in any of which fires the trigger.
	TriggerChannels []string `yaml:"trigger_channels" json:"trigger_channels"`
	// A list of top-level source names which will be started when the trigger fires.
	// Required.
	ControlledSources []string `yaml:"controlled_sources" json:"controlled_sources"`
	// Is a duration the sources will be started for.
	// Required.
	SourceRunDuration time.Duration `yaml:"source_run_duration" json:"source_run_duration"`
	// Required. Must be > 0.
}

// Validate ...
func (c TriggerConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Name, validation.Required),
		validation.Field(&c.TriggerChannels, validation.Required),
		validation.Field(&c.ControlledSources, validation.Required),
		validation.Field(&c.SourceRunDuration, validation.Required, validation.Min(0).Exclusive()),
	)
}

// SinkConfig is the named sink config.
type SinkConfig struct {
	// Name of the sink.
	// Required. Must be unique amongs the sinks.
	//
	// Sink's name is also it's pull API database and retry queue name. So if
	// a sink gets a new name, it will point to empty data storages (no data in
	// the pull API database, empty retry queue, etc).
	// On the other hand, if you give it a name which was once taken by another
	// sink, it will point to the other sink's data. Be careful renaming!
	Name string `yaml:"name" json:"name"`
	// A list of channels (with renames possibly) that will be passed to the underlying
	// sink.
	// Required.
	ExportChannels []ExportedChannelConfig `yaml:"export_channels" json:"export_channels"`
	// Configures the push parameters for the sink.
	PushConfig PushConfig `yaml:"push" json:"push"`
	// Configures the pull parameters for the sink.
	PullConfig PullConfig `yaml:"pull" json:"pull"`
}

// Validate ...
func (c SinkConfig) Validate() error {
	if !c.PushConfig.Enabled && !c.PullConfig.Enabled {
		return fmt.Errorf("either push or pull must be enabled")
	}

	return validation.ValidateStruct(&c,
		validation.Field(&c.Name, validation.Required),
		validation.Field(&c.ExportChannels, validation.Required),
		validation.Field(&c.PushConfig),
		validation.Field(&c.PullConfig),
	)
}

// ExportedChannelConfig is the exported channel config, used only as a part
// of SinkConfig.
type ExportedChannelConfig struct {
	// The name of a channel to pass to the sink.
	Channel string `yaml:"channel" json:"channel"`
	// If not empty, the channel will be exported under this name.
	RenameTo string `yaml:"rename_to" json:"rename_to"`
}

// PushConfig is the push config for a sink.
type PushConfig struct {
	// If Enabled is true, it uses the `Kind` and `Options` parameters to
	// construct a sink and push data to it.
	Enabled bool `yaml:"enabled" json:"enabled"`
	// Enum. One of the sink kinds known in the context. Used by sink factories.
	// Required.
	Kind string `yaml:"kind" json:"kind"`
	// Passed to sink factories along with Kind.
	Options yaml.Node `yaml:"options" json:"options"`
	// QueueConfig is sink's retry queue config.
	QueueConfig QueueConfig `yaml:"queue" json:"queue"`
}

// Validate ...
func (c PushConfig) Validate() error {
	if !c.Enabled {
		return nil
	}

	return validation.ValidateStruct(&c,
		validation.Field(&c.Kind, validation.Required),
		validation.Field(&c.QueueConfig),
	)
}

// QueueConfig is sink's retry queue config.
type QueueConfig struct {
	// If Enabled is true, it will store all the messages to a persistent queue
	// before pushing them to the sink.
	// A separate process will dequeue stored messages in FIFO fashion and push
	// them to the sink. Messages in the queue are not cleared when the process
	// or the machine restart.
	//
	// A message lives in the queue until one of the following happens:
	//  - it is successfully processed
	//  - it's expired via TTL (see `DataTTL`)
	//
	Enabled bool `yaml:"enabled" json:"enabled"`
	// Specifies with which TTL each message will be enqueued.
	// Required to be in the interval (0h; 24h] (must be positive but less or
	// equal to 24 hours).
	// NB: changing this parameter doesn't affect already enqueued messages
	// in any way. So be careful with mixing messages with different TTLs in the
	// same queue.
	DataTTL time.Duration `yaml:"data_ttl" json:"data_ttl"`
}

// Validate ...
func (c QueueConfig) Validate() error {
	if !c.Enabled {
		return nil
	}

	return validation.ValidateStruct(&c,
		validation.Field(
			&c.DataTTL,
			validation.Required,
			validation.Min(0).Exclusive(),
			validation.Max(24*time.Hour),
		),
	)
}

// PullConfig is the pull config for a sink.
type PullConfig struct {
	// If Enabled is true, it will store all the data the sink receives to
	// a time series database. Each channel stored as a separate metric with
	// float64 values.
	Enabled bool `yaml:"enabled" json:"enabled"`
	// Specifies with which TTL each time series data point will be inserted.
	// Required to be in the interval (0h; 2160h] (must be positive but less or
	// equal to 90 days).
	// NB: changing this parameter doesn't affect already inserted data points
	// in any way. So be careful with mixing records with different TTLs in the
	// same DB.
	DataTTL time.Duration `yaml:"data_ttl" json:"data_ttl"`
}

// Validate ...
func (c PullConfig) Validate() error {
	if !c.Enabled {
		return nil
	}

	return validation.ValidateStruct(&c,
		validation.Field(
			&c.DataTTL,
			validation.Required,
			validation.Min(0).Exclusive(),
			validation.Max(90*24*time.Hour),
		),
	)
}

// FallbackLocation is a location used if GPS data cannot be retreived.
type FallbackLocation struct {
	Latitude  float64 `yaml:"latitude" json:"latitude"`
	Longitude float64 `yaml:"longitude" json:"longitude"`
}

// Validate ...
func (fl FallbackLocation) Validate() error {
	return validation.ValidateStruct(&fl,
		validation.Field(&fl.Latitude, validation.Required, validation.Min(-90.0), validation.Max(90.0)),
		validation.Field(&fl.Longitude, validation.Required, validation.Min(-180.0), validation.Max(180.0)),
	)
}

// LocationInjectorConfig is the options for GPS location injector.
type LocationInjectorConfig struct {
	// If Enabled is true, it will inject location info into the specified
	// channels.
	Enabled bool `yaml:"enabled" json:"enabled"`
	// LocatorKind is a name of GPS locator. Used by locator factory.
	// Required.
	LocatorKind string `yaml:"locator_kind" json:"locator_kind"`
	// LocatorOptions is an options for locator, passed to locator factory.
	LocatorOptions yaml.Node `yaml:"locator_options" json:"locator_options"`
	// OutChannelLat is a channel for GPS latitude which will be added by location injector.
	// Required.
	OutChannelLat string `yaml:"out_channel_lat" json:"out_channel_lat"`
	// OutChannelLat is a channel for GPS longitude which will be added by location injector.
	// Required.
	OutChannelLong string `yaml:"out_channel_long" json:"out_channel_long"`
	// FailOnError if set true then locator injector will return error if location cannot be retrieved by locator.
	// If set to false as per default, then error will be ignored and coordinates are set to fallback location.
	// Optional.
	FailOnError bool `yaml:"fail_on_error" json:"fail_on_error"`
	// FallbackLocation is a coordinates used when FailOnError is false and locator returned an error.
	// If this parameter not provided then default latitude and longitude will be zero.
	// Optional.
	FallbackLocation FallbackLocation `yaml:"fallback_location" json:"fallback_location"`
}

// Validate ...
func (c LocationInjectorConfig) Validate() error {
	if !c.Enabled {
		return nil
	}

	return validation.ValidateStruct(&c,
		validation.Field(&c.OutChannelLat, validation.Required),
		validation.Field(&c.OutChannelLong, validation.Required),
	)
}
