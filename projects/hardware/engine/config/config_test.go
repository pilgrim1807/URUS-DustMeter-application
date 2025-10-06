package config

import (
	"context"
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/bazelbuild/rules_go/go/tools/bazel"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/go/errctx"
	"urus.city/projects/hardware/common/go/serde"
	"urus.city/projects/hardware/common/go/types/hashable"
	tsms "urus.city/projects/hardware/common/go/types/timestamp_ms"
	cfact "urus.city/projects/hardware/engine/config/factory"
	"urus.city/projects/hardware/engine/config/parsed"
	"urus.city/projects/hardware/engine/data"
	dserde "urus.city/projects/hardware/engine/data/serde"
	extAggrs "urus.city/projects/hardware/engine/ext/config/aggregate"
	"urus.city/projects/hardware/engine/processor"
	"urus.city/projects/hardware/engine/processor/store/inmem"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/engine/source"
	"urus.city/projects/hardware/kv/nsdb"
	"urus.city/projects/hardware/kv/push/qregistry"
	"urus.city/projects/hardware/kv/testutils/tmpdb"
	"urus.city/projects/hardware/kv/tsdb"
	"urus.city/projects/hardware/locators"
	"urus.city/projects/hardware/locators/static"
	"urus.city/projects/hardware/pull/tsdbregistry"
)

func TestConfigGeneralCases(t *testing.T) {
	testIntegrationCases(t, []integrationTestCase{
		{
			name:           "general case",
			configFilename: "valid_general_case.yaml",
			runFor:         1 * time.Second,

			expOut: map[string][]data.Data{
				"sink01": {
					// the pollable source triggers this emission
					{
						TimestampMS: 0,
						Values: data.Values{
							"poller01/pollable01/x": 100.0,
							"poller01/pollable01/y": 1000.0,
							"proc02/sum":            100.0 + 1000.0,
						},
					},
					// the active source triggers this emission
					{
						TimestampMS: 100,
						Values: data.Values{
							"active01/a":    1.0,
							"renamed_chan":  10.0,
							"computed_chan": 1.0 + 10.0,
						},
					},
					// the active source triggers this emission
					{
						TimestampMS: 700,
						Values: data.Values{
							"active01/a":    2.0,
							"renamed_chan":  20.0,
							"computed_chan": 2.0 + 20.0,
						},
					},
					// the pollable source triggers this emission
					{
						TimestampMS: 800,
						Values: data.Values{
							"poller01/pollable01/x": 200.0,
							"poller01/pollable01/y": 2000.0,
							"proc02/sum":            200.0 + 2000.0,
						},
					},
				},
			},
		},
	})
}

func TestConfigNestedFlowControl(t *testing.T) {
	testIntegrationCases(t, []integrationTestCase{
		{
			name:           "nested flow control with pipeline and fanout",
			configFilename: "valid_nested_flow_control.yaml",
			runFor:         1 * time.Second,

			expOut: map[string][]data.Data{
				"sink01": {
					{
						TimestampMS: 0,
						Values: data.Values{
							"proc01/sum1": 1.0 + 10.0,
							"proc01/sum2": 1.0 + 10.0,
						},
					},
					{
						TimestampMS: 600,
						Values: data.Values{
							"proc01/sum1": 2.0 + 20.0,
							"proc01/sum2": 2.0 + 20.0,
						},
					},
				},
			},
		},
	})
}

func TestConfigTrigger(t *testing.T) {
	testIntegrationCases(t, []integrationTestCase{
		{
			name:           "trigger general case",
			configFilename: "valid_trigger_general_case.yaml",
			runFor:         1 * time.Second,

			expOut: map[string][]data.Data{
				"sink01": {
					{
						TimestampMS: 300,
						Values: data.Values{
							"controlled_source01/a": 1.0,
						},
					},
					{
						TimestampMS: 900,
						Values: data.Values{
							"controlled_source01/a": 2.0,
						},
					},
				},
			},
		},
	})
}

func TestConfigWindow(t *testing.T) {
	testIntegrationCases(t, []integrationTestCase{
		{
			name:           "window with tz offset",
			configFilename: "valid_proc_window_with_tz_offset.yaml",
			runFor:         1 * time.Second,

			expOut: map[string][]data.Data{
				"sink01": {
					// only one window is expected
					{
						// with a tz offset accounted for
						TimestampMS: 50,
						Values: data.Values{
							"proc01/a_avg": (1.0 + 2.0) / 2,
						},
					},
				},
			},
		},
	})
}

func TestLocationInjector(t *testing.T) {
	testIntegrationCases(t, []integrationTestCase{
		{
			name:           "location injector",
			configFilename: "valid_location_injector.yaml",
			runFor:         1 * time.Second,

			expOut: map[string][]data.Data{
				"sink01": {
					{
						TimestampMS: 100,
						Values: data.Values{
							"active01/a": 1,
							"active01/b": 10,
							"test_lat":   10,
							"test_lon":   10,
						},
					},
				},
			},
		},
	})
}

func TestConfigSinkSinkServices(t *testing.T) {
	testIntegrationCases(t, []integrationTestCase{
		{
			name:           "sink push and pull",
			configFilename: "valid_sink_with_push_and_pull_enabled.yaml",
			runFor:         1 * time.Second,

			expOut: map[string][]data.Data{
				"sink01": {
					{
						TimestampMS: 100,
						Values: data.Values{
							"active01/a": 1,
							"active01/b": 10,
						},
					},
				},
			},
			expOutInPullDB: map[string]map[string][]tsdb.Reading[float64]{
				"sink01": {
					"active01/a": {
						{TimestampMS: 100, Value: 1},
					},
					"active01/b": {
						{TimestampMS: 100, Value: 10},
					},
				},
			},
		},
		{
			name:           "sink push with queue",
			configFilename: "valid_sink_with_push_with_queue_enabled.yaml",
			runFor:         1 * time.Second,

			expOut: map[string][]data.Data{
				"sink01": {
					{
						TimestampMS: 100,
						Values: data.Values{
							"active01/a": 1,
							"active01/b": 10,
						},
					},
				},
			},
			expQueuedOut: true,
		},
		{
			name:           "sink push with queue TTL",
			configFilename: "valid_sink_with_push_with_queue_enabled_ttl.yaml",
			runFor:         1 * time.Second,

			expOut: map[string][]data.Data{
				// all data has already expired thanks to TTL
			},
			expQueuedOut: true,
		},
		{
			name:           "sink pull",
			configFilename: "valid_sink_with_pull_enabled.yaml",
			runFor:         1 * time.Second,

			expOut: map[string][]data.Data{},
			expOutInPullDB: map[string]map[string][]tsdb.Reading[float64]{
				"sink01": {
					"active01/a": {
						{TimestampMS: 100, Value: 1},
					},
					"active01/b": {
						{TimestampMS: 100, Value: 10},
					},
				},
			},
		},
		{
			name:           "sink pull TTL",
			configFilename: "valid_sink_with_pull_enabled_ttl.yaml",
			runFor:         1 * time.Second,

			expOut: map[string][]data.Data{
				"sink01": {
					{
						TimestampMS: 100,
						Values: data.Values{
							"active01/a": 1,
							"active01/b": 10,
						},
					},
				},
			},
			expOutInPullDB: map[string]map[string][]tsdb.Reading[float64]{
				"sink01": {
					// all data has already expired thanks to TTL
				},
			},
		},
	})
}

func TestConfigErrorContext(t *testing.T) {
	testIntegrationCases(t, []integrationTestCase{
		// sources
		{
			name:           "source validation error",
			configFilename: "invalid_source_validation_error.yaml",

			expErr:            []string{"validation failed", "emission_period"},
			expErrContextLine: 3,
		},
		{
			name:           "source unknown kind error",
			configFilename: "invalid_source_unknown_kind.yaml",

			expErr:            []string{"unknown kind 'UNKNOWNKIND'"},
			expErrContextLine: 3,
		},

		// pollable sources
		{
			name:           "pollable source validation error",
			configFilename: "invalid_pollable_source_validation_error.yaml",

			expErr:            []string{"validation failed", "some_option"},
			expErrContextLine: 8,
		},
		{
			name:           "pollable source unknown kind error",
			configFilename: "invalid_pollable_source_unknown_kind.yaml",

			expErr:            []string{"unknown kind 'UNKNOWNKIND'"},
			expErrContextLine: 8,
		},

		// processors
		{
			name:           "proc validation error",
			configFilename: "invalid_proc_validation_error.yaml",

			expErr:            []string{"validation failed", "in_channel_x"},
			expErrContextLine: 4,
		},
		{
			name:           "proc unknown kind error",
			configFilename: "invalid_proc_unknown_kind.yaml",

			expErr:            []string{"unknown kind 'UNKNOWNKIND'"},
			expErrContextLine: 11,
		},
		{
			name:           "proc schema check error",
			configFilename: "invalid_proc_schema_check_error.yaml",

			expErr:            []string{"schema check error", "active01/a", "active01/b"},
			expErrContextLine: 11,
		},

		// triggers
		{
			name:           "trigger validation error",
			configFilename: "invalid_trigger_validation_error.yaml",

			expErr:            []string{"validation failed", "source_run_duration", "trigger_channels", "controlled_sources"},
			expErrContextLine: 21,
		},
		{
			name:           "trigger source resolution error",
			configFilename: "invalid_trigger_source_resolution_error.yaml",

			expErr:            []string{"failed to resolve sources", "MISSINGSOURCE"},
			expErrContextLine: 21,
		},
		{
			name:           "trigger schema check error",
			configFilename: "invalid_trigger_schema_check_error.yaml",

			expErr:            []string{"schema check error", "MISSINGCHANNEL"},
			expErrContextLine: 21,
		},

		//  sinks
		{
			name:           "sink validation error",
			configFilename: "invalid_sink_validation_error.yaml",

			expErr:            []string{"validation failed", "test_handle"},
			expErrContextLine: 3,
		},
		{
			name:           "sink no push or pull validation error",
			configFilename: "invalid_sink_no_push_or_pull_enabled.yaml",

			expErr:            []string{"validation failed", "either push or pull must be enabled"},
			expErrContextLine: 2,
		},
		{
			name:           "sink push queue params validation error",
			configFilename: "invalid_sink_with_push_queue_params_validation_error.yaml",

			expErr:            []string{"validation failed", "push", "queue", "data_ttl"},
			expErrContextLine: 9,
		},
		{
			name:           "sink pull api validation error",
			configFilename: "invalid_sink_with_pull_api_enabled_validation_error.yaml",

			expErr:            []string{"validation failed", "pull", "data_ttl"},
			expErrContextLine: 9,
		},
		{
			name:           "sink unknown kind error",
			configFilename: "invalid_sink_unknown_kind.yaml",

			expErr:            []string{"unknown kind 'UNKNOWNKIND'"},
			expErrContextLine: 3,
		},
		{
			name:           "sink schema check error",
			configFilename: "invalid_sink_schema_check_error.yaml",

			expErr:            []string{"schema check error", "active01/a", "active01/b"},
			expErrContextLine: 3,
		},
		// location injector
		{
			name:           "location injector validation error",
			configFilename: "invalid_location_injector_validation_error.yaml",

			expErr:            []string{"validation failed", "out_channel_lat", "out_channel_long"},
			expErrContextLine: 9,
		},
		{
			name:           "locator unknown kind",
			configFilename: "invalid_location_injector_unknown_kind.yaml",

			expErr:            []string{"unknown kind 'unknown'; available: [test_locator]"},
			expErrContextLine: 9,
		},
		{
			name:           "locator validation error",
			configFilename: "invalid_locator_validation_error.yaml",

			expErr:            []string{"validation failed", "test_option"},
			expErrContextLine: 9,
		},
	})
}

type integrationTestCase struct {
	name           string
	configFilename string

	runFor time.Duration

	expOut            map[string][]data.Data
	expQueuedOut      bool
	expOutInPullDB    map[string]map[string][]tsdb.Reading[float64] // read as: map[sinkName]map[channelName][]reading
	expErr            []string
	expErrContextLine int
}

func testIntegrationCases(t *testing.T, cases []integrationTestCase) {
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			filename := "projects/hardware/engine/config/testdata/integration/" + tc.configFilename
			//lint:ignore SA1019 (deprecated)
			configFullPath := lo.Must(bazel.Runfile(filename))

			collectedData := map[string][]data.Data{}

			kvdb, cleanup, err := tmpdb.New()
			defer cleanup()
			r.NoError(err)

			ndb, err := nsdb.New(kvdb)
			r.NoError(err)

			tsdbRegistry, err := tsdbregistry.New(tsdbregistry.Params[float64]{
				RootDB: ndb.Namespace([]byte("pull")),
				SerDe:  &serde.Float64{},
			})
			r.NoError(err)

			ft := newFakeTimeStartingNow()

			qRegistry := qregistry.New[*data.ImmutableData](
				ndb.Namespace([]byte("queues")),
				&dserde.ImmutableDataProtobuf{},
			)

			p := newParserWithTimeNow(
				newTestSourceFactory(),
				newTestPollableSourceFactory(),
				newTestProcessorFactory,
				extAggrs.NewAggregateFactory(),
				newTestSinkFactory(collectedData),
				newTestLocatorFactory(),
				inmem.New(),
				tsdbRegistry,
				qRegistry,
				ft.Now,
			)

			res, err := p.ParseYAMLFromFile(configFullPath)

			if len(tc.expErr) > 0 {
				for _, expE := range tc.expErr {
					r.ErrorContains(err, expE, "expected error: %v", tc.expErr)
				}

				if tc.expErrContextLine > 0 {
					spans := errctx.SpansByContext[*ErrorContext](err)
					lastSpan := spans[len(spans)-1]
					r.NotNil(lastSpan.Context)
					r.Equal(tc.expErrContextLine, lastSpan.Context.Node.Line)
				}

				return
			}
			if err != nil {
				fmt.Println(FormatError(err, filename, 1))
			}
			r.NoError(err)

			ctx, cancel := context.WithTimeout(context.Background(), tc.runFor)
			defer cancel()

			err = res.Run(ctx)
			r.Error(err)
			r.ErrorIs(err, context.DeadlineExceeded)

			if tc.expQueuedOut {
				// we expect the data to be available only after we run the queues
				// so check there's no data present before we run them
				t.Run("check no data in sink before running queues", func(t *testing.T) {
					requireEqualData(require.New(t), map[string][]data.Data{}, collectedData, 50*time.Millisecond)
				})

				ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
				defer cancel()

				// run the queues
				err := qRegistry.Run(ctx)
				r.Error(err)
				r.ErrorIs(err, context.DeadlineExceeded)

				// and then the regular check below kicks in
			}

			t.Run("check data in sink", func(t *testing.T) {
				requireEqualData(require.New(t), tc.expOut, collectedData, 50*time.Millisecond)
			})
			t.Run("check data in database", func(t *testing.T) {
				requirePullDataExposed(require.New(t), tc.expOutInPullDB, tsdbRegistry, 50*time.Millisecond)
			})
		})
	}
}

func requireEqualData(
	r *require.Assertions,
	exp map[string][]data.Data,
	act map[string][]data.Data,
	tsQuantum time.Duration,
) {
	actNorm := lo.MapValues(act, func(ds []data.Data, _ string) []data.Data {
		return lo.Map(ds, func(d data.Data, _ int) data.Data {
			d.TimestampMS = d.TimestampMS.Trunc(tsQuantum)
			return d
		})
	})

	r.Equal(exp, actNorm)
}

func requirePullDataExposed(
	r *require.Assertions,
	expData map[string]map[string][]tsdb.Reading[float64],
	tsdbRegistry *tsdbregistry.Registry[float64],
	tsQuantum time.Duration,
) {
	exposedDBs := tsdbRegistry.ListDatabases()

	r.ElementsMatch(
		lo.Keys(expData),
		lo.Map(exposedDBs, func(db tsdbregistry.ExposedTSDB[float64], _ int) string {
			return db.Params.Name
		}),
	)

	for _, eDB := range exposedDBs {
		for expMetric, expReadings := range expData[eDB.Params.Name] {
			allMetricData, err := eDB.TSDB.RangeReadings(expMetric, tsdb.NewClosedRange(
				tsms.TimestampMS(0),
				tsms.TimestampMS(math.MaxInt64),
			))
			r.NoError(err)
			r.Equal(
				expReadings,
				normalizeReadings(allMetricData, tsQuantum),
				"database: %v metric: %v",
				eDB.Params.Name,
				expMetric,
			)
		}
	}
}

//
// here come some test factories, entities they produce and their configs
//

// sources
type testSourceConfig struct {
	EmissionStartDelay time.Duration `yaml:"emission_start_delay" json:"emission_start_delay"`
	EmissionPeriod     time.Duration `yaml:"emission_period" json:"emission_period"`
}

func (c testSourceConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.EmissionPeriod, validation.Required),
	)
}

// active sources
type testSourceFactory struct {
	cfact.Factory[parsed.Unit, source.RunnableSource]
}

var _ cfact.Factory[parsed.Unit, source.RunnableSource] = (*testSourceFactory)(nil)

func newTestSourceFactory() *testSourceFactory {
	sf := &testSourceFactory{}

	sf.Factory = cfact.MapFactory[parsed.Unit, source.RunnableSource]{
		"test_active_source": cfact.MapParams(sf.mkTestSource),
	}

	return sf
}

func (sf *testSourceFactory) mkTestSource(cfg testSourceConfig) parsed.Value[parsed.Unit, source.RunnableSource] {
	return parsed.Ok(
		func(parsed.Unit) (source.RunnableSource, error) {
			return &testSource{
				iter:  1,
				outCh: make(chan data.Values),
				cfg:   cfg,
			}, nil
		},
	)
}

type testSource struct {
	iter  int
	outCh chan data.Values
	cfg   testSourceConfig
}

var _ source.RunnableSource = (*testSource)(nil)

func (s *testSource) Out() <-chan data.Values {
	return s.outCh
}

func (s *testSource) OutputChannels() []schema.Channel {
	return []schema.Channel{"a", "b"}
}

func (s *testSource) Run(ctx context.Context) error {
	time.Sleep(s.cfg.EmissionStartDelay)

	emit := func() error {
		select {
		case s.outCh <- data.Values{
			"a": float64(s.iter) * 1.0,
			"b": float64(s.iter) * 10.0,
		}:
			s.iter++

		case <-ctx.Done():
			return ctx.Err()
		}

		return nil
	}

	err := emit()
	if err != nil {
		return err
	}

	ticker := time.NewTicker(s.cfg.EmissionPeriod)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			err := emit()
			if err != nil {
				return err
			}

		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

//
// pollable sources
//

type testPollableSourceConfig struct {
	SomeOption int `yaml:"some_option" json:"some_option"`
}

func (c testPollableSourceConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.SomeOption, validation.Min(0)),
	)
}

type testPollableSourceFactory struct {
	cfact.Factory[parsed.Unit, source.PollableSource]
}

var _ cfact.Factory[parsed.Unit, source.PollableSource] = (*testPollableSourceFactory)(nil)

func newTestPollableSourceFactory() cfact.Factory[parsed.Unit, source.PollableSource] {
	sf := &testPollableSourceFactory{}

	sf.Factory = cfact.MapFactory[parsed.Unit, source.PollableSource]{
		"test_pollable_source": cfact.MapParams(sf.mkTestSource),
	}

	return sf
}

func (sf *testPollableSourceFactory) mkTestSource(cfg testPollableSourceConfig) parsed.Value[parsed.Unit, source.PollableSource] {
	return parsed.Ok(
		func(parsed.Unit) (source.PollableSource, error) {
			return &testPollableSource{
				iter: 1,
				cfg:  cfg,
			}, nil
		},
	)
}

type testLocatorConfig struct {
	TestOption int `yaml:"test_option" json:"test_option"`
}

func (cfg testLocatorConfig) Validate() error {
	return validation.ValidateStruct(&cfg,
		validation.Field(&cfg.TestOption, validation.Min(0)),
	)
}

type testLocatorFactory struct {
	cfact.Factory[parsed.Unit, locators.Locator]
}

func (lf *testLocatorFactory) mkTestLocator(cfg testLocatorConfig) parsed.Value[parsed.Unit, locators.Locator] {
	return parsed.Ok(
		func(parsed.Unit) (locators.Locator, error) {
			return static.New(static.Config{
				Latitude:  10,
				Longitude: 10,
			})
		},
	)
}

func newTestLocatorFactory() cfact.Factory[parsed.Unit, locators.Locator] {
	lf := &testLocatorFactory{}

	lf.Factory = cfact.MapFactory[parsed.Unit, locators.Locator]{
		"test_locator": cfact.MapParams(lf.mkTestLocator),
	}

	return lf
}

type testPollableSource struct {
	iter int
	cfg  testPollableSourceConfig
}

var _ source.PollableSource = (*testPollableSource)(nil)

func (s *testPollableSource) OutputChannels() []schema.Channel {
	return []schema.Channel{"x", "y"}
}

func (s *testPollableSource) Poll(context.Context) (data.Values, error) {
	vals := data.Values{
		"x": float64(s.iter) * 100.0,
		"y": float64(s.iter) * 1000.0,
	}
	s.iter++

	return vals, nil
}

//
// processors
//

type testProcessorFactory struct {
	tzOffset time.Duration

	cfact.Factory[parsed.Unit, processor.Provider]
}

var _ cfact.Factory[parsed.Unit, processor.Provider] = (*testProcessorFactory)(nil)

func newTestProcessorFactory(tzOffset time.Duration) cfact.Factory[parsed.Unit, processor.Provider] {
	pf := &testProcessorFactory{
		tzOffset: tzOffset,
	}

	pf.Factory = cfact.MapFactory[parsed.Unit, processor.Provider]{
		"test_processor": cfact.MapParams(pf.mkTestProcessorProvider),
	}

	return pf
}

type testProcessorConfig struct {
	InChannelX string `yaml:"in_channel_x" json:"in_channel_x"`
	InChannelY string `yaml:"in_channel_y" json:"in_channel_y"`
	OutChannel string `yaml:"out_channel" json:"out_channel"`
}

func (c testProcessorConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.InChannelX, validation.Required),
		validation.Field(&c.InChannelY, validation.Required),
		validation.Field(&c.OutChannel, validation.Required),
	)
}

func (pf *testProcessorFactory) mkTestProcessorProvider(
	cfg testProcessorConfig,
) parsed.Value[parsed.Unit, processor.Provider] {
	return parsed.Ok(
		func(parsed.Unit) (processor.Provider, error) {
			return processor.NewCombineProvider(&processor.CombineBasicOp{
				OpName: "test prov",
				OpInputChannels: []schema.Channel{
					cfg.InChannelX,
					cfg.InChannelY,
				},
				OpOutputChannels: []schema.Channel{
					cfg.OutChannel,
				},
				OpHashableParams: hashable.String("test_prov"),
				CombineFn: func(vals *data.ImmutableValues) (*data.ImmutableValues, error) {
					return data.BuildImmutableValues(func(b *data.ImmutableValuesBuilder) {
						b.Set(
							cfg.OutChannel,
							vals.GetWithDefault(cfg.InChannelX, 0)+
								vals.GetWithDefault(cfg.InChannelY, 0),
						)
					}), nil
				},
			})
		},
	)
}

// sinks
type testSinkFactory struct {
	cfact.Factory[parsed.Unit, processor.Sink]

	dataCollector map[string][]data.Data
}

var _ cfact.Factory[parsed.Unit, processor.Sink] = (*testSinkFactory)(nil)

func newTestSinkFactory(dataCollector map[string][]data.Data) *testSinkFactory {
	sf := &testSinkFactory{
		dataCollector: dataCollector,
	}

	sf.Factory = cfact.MapFactory[parsed.Unit, processor.Sink]{
		"test_sink": cfact.MapParams(sf.mkTestSink),
	}

	return sf
}

type testSinkConfig struct {
	TestHandle string `yaml:"test_handle" json:"test_handle"`
}

func (c testSinkConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.TestHandle, validation.Required),
	)
}

func (sf *testSinkFactory) mkTestSink(
	cfg testSinkConfig,
) parsed.Value[parsed.Unit, processor.Sink] {
	return parsed.Ok(
		func(parsed.Unit) (processor.Sink, error) {
			return &testSink{
				cfg:           cfg,
				dataCollector: sf.dataCollector,
			}, nil
		},
	)
}

type testSink struct {
	cfg           testSinkConfig
	dataCollector map[string][]data.Data
}

var _ processor.Sink = (*testSink)(nil)

func (s *testSink) Process(_ context.Context, d *data.ImmutableData) error {
	s.dataCollector[s.cfg.TestHandle] = append(
		s.dataCollector[s.cfg.TestHandle],
		d.ToMutable(),
	)

	return nil
}

func (*testSink) CheckSchema([]schema.ChannelWithSyncGroups) (err error) {
	return nil
}

type fakeTime struct {
	start time.Time
}

func newFakeTimeStartingNow() *fakeTime {
	return &fakeTime{
		start: time.Now(),
	}
}

func (ft *fakeTime) Now() time.Time {
	return time.Unix(0, 0).Add(time.Since(ft.start))
}

func normalizeReadings(rs []tsdb.Reading[float64], tsQuantum time.Duration) []tsdb.Reading[float64] {
	return lo.Map(rs, func(r tsdb.Reading[float64], _ int) tsdb.Reading[float64] {
		r.TimestampMS = r.TimestampMS.Trunc(tsQuantum)
		return r
	})
}
