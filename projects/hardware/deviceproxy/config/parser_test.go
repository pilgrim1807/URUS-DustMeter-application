package config

import (
	"context"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	cfact "urus.city/projects/hardware/engine/config/factory"
	"urus.city/projects/hardware/engine/config/parsed"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/engine/source"
)

func TestParser(t *testing.T) {
	r := require.New(t)
	ctx := context.Background()

	sfact := newTestPollableSourceFactory()

	parser := NewParser(sfact)
	devices, err := parser.ParseYAMLFromFile("testdata/config_valid.yaml")
	r.NoError(err)
	r.ElementsMatch([]string{
		"device1",
		"device2",
	}, lo.Keys(devices))
	r.Equal(data.Values{"ch1": 1.0}, lo.Must(devices["device1"].Poll(ctx)))
	r.Equal(data.Values{"ch2": 2.0}, lo.Must(devices["device2"].Poll(ctx)))
}

type testDeviceConfig struct {
	Channel schema.Channel `yaml:"channel" json:"channel"`
	Value   float64        `yaml:"value" json:"value"`
}

func (c testDeviceConfig) Validate() error {
	return nil
}

type testSourceFactory struct {
	cfact.Factory[parsed.Unit, source.PollableSource]
}

func newTestPollableSourceFactory() cfact.Factory[parsed.Unit, source.PollableSource] {
	sf := &testSourceFactory{}
	sf.Factory = cfact.MapFactory[parsed.Unit, source.PollableSource]{
		"test_device": cfact.MapParams(sf.mkTestSource),
	}
	return sf
}

func (f *testSourceFactory) mkTestSource(cfg testDeviceConfig) parsed.Value[parsed.Unit, source.PollableSource] {
	return parsed.Ok(func(parsed.Unit) (source.PollableSource, error) {
		return &testSource{
			channel: cfg.Channel,
			value:   cfg.Value,
		}, nil
	})
}

type testSource struct {
	channel schema.Channel
	value   float64
}

var _ source.PollableSource = (*testSource)(nil)

func (s *testSource) OutputChannels() []schema.Channel {
	return []schema.Channel{s.channel}
}

func (s *testSource) Poll(_ context.Context) (data.Values, error) {
	return data.Values{
		s.channel: s.value,
	}, nil
}
