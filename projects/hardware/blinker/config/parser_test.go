package config

import (
	"context"
	"fmt"
	"testing"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/golang/mock/gomock"
	"github.com/pkg/errors"
	"github.com/stretchr/testify/require"
	"golang.org/x/sync/errgroup"

	"urus.city/projects/hardware/common/go/errctx"
	"urus.city/projects/hardware/blinker"
	act "urus.city/projects/hardware/blinker/actions"
	btu "urus.city/projects/hardware/blinker/testutils"
	ecfg "urus.city/projects/hardware/engine/config"
	cfact "urus.city/projects/hardware/engine/config/factory"
	"urus.city/projects/hardware/engine/config/parsed"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/engine/source"
)

func TestParserHappyPath(t *testing.T) {
	var (
		r        = require.New(t)
		mockCtrl = gomock.NewController(t)
		ctx      = context.Background()
	)

	filename := "testdata/config_valid.yaml"

	// use the recording switch implementation to collect
	// all on/offs from a gpio output
	sw := btu.NewSwitch(t)
	outSW := &switchOutput{sw: sw}

	gpioM := NewMockGPIO(mockCtrl)

	// pretend to have one gpio output named 'pin1'
	gpioM.EXPECT().GetOutput("pin1").Return(outSW, nil)

	parser := NewParser(
		ecfg.NewCoreSourceFactory(nil, newTestPollableSourceFactory()),
		gpioM,
	)
	res, err := parser.ParseYAMLFromFile(filename)
	if err != nil {
		fmt.Println(ecfg.FormatError(err, filename, 1))
	}
	r.NoError(err)

	// We're gonna run it for 3 seconds:
	//  - the runner itself
	//  - the additional runnable functions returned by the parser
	//  - the examplar blinker (see below)

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	eg, ctx := errgroup.WithContext(ctx)

	eg.Go(func() error {
		err := res.Runner.Run(ctx)
		return errors.Wrapf(err, "runner")
	})

	for i, rnbl := range parser.runnables {
		i := i
		rnbl := rnbl
		eg.Go(func() error {
			err := rnbl(ctx)
			return errors.Wrapf(err, "runnable #%v", i)
		})
	}

	// Run the exemplar blinker.
	// We create another Blinker instance, run it and send status change
	// commands to it. We pass a recording switch to it, so later we can compare
	// what this switch will have recordered with what the switch used in the
	// GPIO mock will have recordered.
	// In other words, the exemplar blinker produces the expected data –
	// the data we compare our result against.
	exemplarSw := btu.NewSwitch(t)
	exemplarBl := blinker.New(act.NewActionReceiver(exemplarSw), blinker.PowerLEDCases())

	eg.Go(func() error {
		err := exemplarBl.Run(ctx)
		if err != nil {
			return errors.Wrapf(err, "run exemplar blinker")
		}

		return nil
	})

	// Send expected status updates to the exemplar blinker.
	// We reproduce the sequence of status changes we expect our blinker
	// inside the sink (the one we're testing) will receive. The sleep duration
	// here is equal to the poll interval in the config). We kinda simulate
	// the polls.
	eg.Go(func() error {
		statuses := []blinker.PowerStatus{
			{ExtPower: true, LowBatt: false},
			{ExtPower: true, LowBatt: true},
			{ExtPower: false, LowBatt: false},
			{ExtPower: false, LowBatt: true},
		}

		i := 0

		for {
			if i > 0 {
				time.Sleep(753 * time.Millisecond)
			}

			st := statuses[i%len(statuses)]

			err := exemplarBl.HandleNewStatus(ctx, st)
			if err != nil {
				return errors.Wrapf(err, "handle status %v", st)
			}

			i++
		}
	})

	err = eg.Wait()
	r.Error(err)
	t.Logf("errgroup exited with: %v", err)
	r.ErrorIs(err, context.DeadlineExceeded)

	// sanity check
	r.NotEmpty(exemplarSw.Spans())

	btu.RequireEqualSpans(t, exemplarSw.Spans(), sw.Spans())
}

func TestParserErrors(t *testing.T) {
	cases := []errorTestCase{
		{
			name:           "invalid schema (missing channel)",
			configFilename: "testdata/config_invalid_schema.yaml",
			gpioOutputs:    []string{"pin1"},

			expErr:            []string{"missing channels", "F_ME"},
			expErrContextLine: 20,
		},
		{
			name:                   "invalid gpio output (nonexistent output name)",
			configFilename:         "testdata/config_invalid_gpio_output.yaml",
			nonexistentGPIOOutputs: []string{"WTF_IS_THIS"},

			expErr:            []string{"nonexistent GPIO output requested", "WTF_IS_THIS"},
			expErrContextLine: 20,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var (
				r        = require.New(t)
				mockCtrl = gomock.NewController(t)
			)

			gpioM := NewMockGPIO(mockCtrl)

			for _, outputName := range tc.gpioOutputs {
				sw := btu.NewSwitch(t)
				outSW := &switchOutput{sw: sw}

				gpioM.EXPECT().
					GetOutput(outputName).
					Return(outSW, nil)
			}

			for _, outputName := range tc.nonexistentGPIOOutputs {
				gpioM.EXPECT().
					GetOutput(outputName).
					Return(nil, fmt.Errorf("nonexistent GPIO output requested"))
			}

			parser := NewParser(
				ecfg.NewCoreSourceFactory(nil, newTestPollableSourceFactory()),
				gpioM,
			)

			_, err := parser.ParseYAMLFromFile(tc.configFilename)
			if err != nil {
				fmt.Println(ecfg.FormatError(err, tc.configFilename, 1))
			}
			r.Error(err)
			for _, expE := range tc.expErr {
				r.ErrorContains(err, expE, "expected error: %v", tc.expErr)
			}

			if tc.expErrContextLine > 0 {
				spans := errctx.SpansByContext[*ecfg.ErrorContext](err)
				lastSpan := spans[len(spans)-1]
				r.NotNil(lastSpan.Context)
				r.Equal(tc.expErrContextLine, lastSpan.Context.Node.Line)
			}
		})
	}
}

type errorTestCase struct {
	name                   string
	configFilename         string
	gpioOutputs            []string
	nonexistentGPIOOutputs []string

	expErr            []string
	expErrContextLine int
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
		return &testSource{
			channel: cfg.Channel,
			values:  cfg.Values,
		}, nil
	})
}

type testSource struct {
	iter    int
	channel schema.Channel
	values  []float64
}

var _ source.PollableSource = (*testSource)(nil)

func (s *testSource) OutputChannels() []schema.Channel {
	return []schema.Channel{s.channel}
}

func (s *testSource) Poll(_ context.Context) (data.Values, error) {
	iter := s.iter
	s.iter++
	return data.Values{
		s.channel: s.values[iter%len(s.values)],
	}, nil
}

type switchOutput struct {
	sw *btu.Switch
}

func (swo *switchOutput) Write(x bool) error {
	return swo.sw.Switch(x)
}
