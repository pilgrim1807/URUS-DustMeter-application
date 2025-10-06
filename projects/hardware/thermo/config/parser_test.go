package config

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/golang/mock/gomock"
	"github.com/pkg/errors"
	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/go/errctx"
	ecfg "urus.city/projects/hardware/engine/config"
	cfact "urus.city/projects/hardware/engine/config/factory"
	"urus.city/projects/hardware/engine/config/parsed"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/engine/source"
	"urus.city/projects/hardware/thermo/conditions/factory"
)

func TestParserOk(t *testing.T) {
	r := require.New(t)
	ctrl := gomock.NewController(t)

	srcFactory := newTestPollableSourceFactory()

	gpioM := NewMockGPIO(ctrl)
	testPin := newTestPin()

	gpioM.EXPECT().GetOutput("test_heater").Return(testPin, nil).Times(1)

	parser := NewParser(
		ecfg.NewCoreSourceFactory(nil, srcFactory),
		factory.NewConditionFactory(),
		gpioM,
	)

	res, err := parser.ParseYAMLFromFile("testdata/config_valid.yaml")
	r.NoError(err)
	r.NotNil(res.Heater)

	ctx, cancel := context.WithTimeout(context.Background(), 350*time.Millisecond)
	defer cancel()

	err = res.Runner.Run(ctx)
	r.Error(err)
	r.ErrorIs(err, context.DeadlineExceeded)
	r.Equal([]bool{false, false, true, false}, testPin.states)
}

func TestMultipleConditions(t *testing.T) {
	r := require.New(t)
	ctrl := gomock.NewController(t)

	srcFactory := newTestPollableSourceFactory()

	gpioM := NewMockGPIO(ctrl)
	testPin := newTestPin()

	gpioM.EXPECT().GetOutput("test_heater").Return(testPin, nil).Times(1)

	parser := NewParser(
		ecfg.NewCoreSourceFactory(nil, srcFactory),
		factory.NewConditionFactory(),
		gpioM,
	)

	res, err := parser.ParseYAMLFromFile("testdata/config_valid_multiple_conditions.yaml")
	r.NoError(err)
	r.NotNil(res.Heater)

	ctx, cancel := context.WithTimeout(context.Background(), 450*time.Millisecond)
	defer cancel()

	err = res.Runner.Run(ctx)
	r.Error(err)
	r.ErrorIs(err, context.DeadlineExceeded)
	r.Equal([]bool{false, false, false, false, true}, testPin.states)
}

func TestParserDataTimeout(t *testing.T) {
	r := require.New(t)
	ctrl := gomock.NewController(t)

	srcFactory := newTestPollableSourceFactory()

	gpioM := NewMockGPIO(ctrl)
	testPin := newTestPin()

	gpioM.EXPECT().GetOutput("test_heater").Return(testPin, nil).Times(1)

	parser := NewParser(
		ecfg.NewCoreSourceFactory(nil, srcFactory),
		factory.NewConditionFactory(),
		gpioM,
	)

	res, err := parser.ParseYAMLFromFile("testdata/config_data_timeout.yaml")
	r.NoError(err)

	ctx, cancel := context.WithTimeout(context.Background(), 800*time.Millisecond)
	defer cancel()

	err = res.Runner.Run(ctx)
	r.Error(err)
	r.ErrorIs(err, context.DeadlineExceeded)
	r.Equal([]bool{false, true, false, false}, testPin.states)
}

func TestParseErrors(t *testing.T) {
	cases := []struct {
		name          string
		config        string
		gpioOutput    string
		gpioOutputErr error

		expErr        []string
		expErrCtxLine int
	}{
		{
			name:       "invalid schema (missing channel)",
			config:     "testdata/config_invalid_schema.yaml",
			gpioOutput: "pin1",

			expErr:        []string{"missing channels", "whut"},
			expErrCtxLine: 13,
		},
		{
			name:          "invalid gpio output (nonexistent output name)",
			config:        "testdata/config_invalid_pin.yaml",
			gpioOutput:    "whut",
			gpioOutputErr: errors.New("nonexistent GPIO output requested"),

			expErr:        []string{"nonexistent GPIO output requested"},
			expErrCtxLine: 14,
		},
		{
			name:       "invalid conditions (no required condition)",
			config:     "testdata/config_invalid_conditions.yaml",
			gpioOutput: "pin1",

			expErr:        []string{"at least one conditions must be configured as required"},
			expErrCtxLine: 16,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)
			mockCtrl := gomock.NewController(t)

			gpioM := NewMockGPIO(mockCtrl)
			if tc.gpioOutput != "" {
				gpioM.EXPECT().
					GetOutput(tc.gpioOutput).
					Return(newTestPin(), tc.gpioOutputErr)
			}

			parser := NewParser(
				ecfg.NewCoreSourceFactory(nil, newTestPollableSourceFactory()),
				factory.NewConditionFactory(),
				gpioM,
			)

			_, err := parser.ParseYAMLFromFile(tc.config)
			if err != nil {
				fmt.Println(ecfg.FormatError(err, tc.config, 1))
			}
			r.Error(err)
			for _, expE := range tc.expErr {
				r.ErrorContains(err, expE, "expected error: %v", tc.expErr)
			}

			if tc.expErrCtxLine > 0 {
				spans := errctx.SpansByContext[*ecfg.ErrorContext](err)
				lastSpan := spans[len(spans)-1]
				r.NotNil(lastSpan.Context)
				r.Equal(tc.expErrCtxLine, lastSpan.Context.Node.Line)
			}
		})
	}
}

type testDeviceConfig struct {
	Channel schema.Channel `yaml:"channel" json:"channel"`
	Values  []float64      `yaml:"values" json:"values"`
}

func (c testDeviceConfig) Validate() error {
	return validation.ValidateStruct(
		&c,
		validation.Field(&c.Channel, validation.Required),
		validation.Field(&c.Values, validation.Required),
	)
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
		return newTestSource(cfg.Channel, cfg.Values)
	})
}

type testSource struct {
	channel schema.Channel
	values  []float64
}

func (s *testSource) OutputChannels() []schema.Channel {
	return []schema.Channel{s.channel}
}

func (s *testSource) Poll(_ context.Context) (data.Values, error) {
	var val float64

	if len(s.values) > 0 {
		val, s.values = s.values[0], s.values[1:]
		return data.Values{
			s.channel: val,
		}, nil
	}

	return nil, nil
}

type testPin struct {
	states []bool
	mux    sync.Mutex
}

func (p *testPin) Write(state bool) error {
	p.mux.Lock()
	defer p.mux.Unlock()

	p.states = append(p.states, state)
	return nil
}

func newTestSource(channel string, values []float64) (source.PollableSource, error) {
	return &testSource{
		channel: channel,
		values:  values,
	}, nil
}

func newTestPin() *testPin {
	return &testPin{}
}
