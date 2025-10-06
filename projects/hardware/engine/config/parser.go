package config

import (
	"fmt"
	"time"

	"github.com/pkg/errors"
	"github.com/samber/lo"

	"urus.city/projects/hardware/common/yamlconfig"
	cfact "urus.city/projects/hardware/engine/config/factory"
	"urus.city/projects/hardware/engine/config/parsed"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/ext/locator"
	"urus.city/projects/hardware/engine/processor"
	"urus.city/projects/hardware/engine/runner"
	"urus.city/projects/hardware/engine/source"
	"urus.city/projects/hardware/kv/queue"
	"urus.city/projects/hardware/kv/tsdb"
	"urus.city/projects/hardware/locators"
	"urus.city/projects/hardware/pull/tsdbregistry"
)

// Parser it the one who parses YAML and returns a ready-to-run runner.Runner.
// Uses a combination of internal and factories for various entity types.
// It keeps track where each error is originated in the source YAML and uses it
// for rigorous error reporting.
type Parser struct {
	yamlconfig.Parser[Config, *runner.Runner]

	srcFactory      cfact.Factory[parsed.Unit, source.RunnableSource]
	sinkFactory     cfact.Factory[parsed.Unit, processor.Sink]
	mkProcFactory   func(time.Duration) cfact.Factory[parsed.Unit, processor.Provider]
	aggrProvFactory cfact.Factory[parsed.Unit, processor.AggregateProvider]
	locatorFactory  cfact.Factory[parsed.Unit, locators.Locator]
	store           processor.Store
	tsdbRegistry    TSDBRegistry
	qRegistry       QRegistry
	timeNow         func() time.Time
}

// TSDBRegistry is the minial interface of the TSDB Registry the parser uses
// to configure exposed pull API databases.
type TSDBRegistry interface {
	ExposeDatabase(dbParams tsdbregistry.ExposedTSDBParams[float64]) (*tsdb.Database[float64], error)
}

// QRegistry is the minial interface of the Queue Registry the parser uses
// to configure queues.
type QRegistry interface {
	AddQueue(name string, handler queue.Handler[*data.ImmutableData]) (*queue.Queue[*data.ImmutableData], error)
}

// NewParser makes a new parser isntance.
func NewParser(
	sourceFactory cfact.Factory[parsed.Unit, source.RunnableSource],
	pollableSourceFactory cfact.Factory[parsed.Unit, source.PollableSource],
	mkProcFactory func(time.Duration) cfact.Factory[parsed.Unit, processor.Provider],
	aggrProvFactory cfact.Factory[parsed.Unit, processor.AggregateProvider],
	sinkFactory cfact.Factory[parsed.Unit, processor.Sink],
	locatorFactory cfact.Factory[parsed.Unit, locators.Locator],
	store processor.Store,
	tsdbRegistry TSDBRegistry,
	qRegistry QRegistry,
) *Parser {
	return newParserWithTimeNow(
		sourceFactory,
		pollableSourceFactory,
		mkProcFactory,
		aggrProvFactory,
		sinkFactory,
		locatorFactory,
		store,
		tsdbRegistry,
		qRegistry,
		time.Now,
	)
}

func newParserWithTimeNow(
	sourceFactory cfact.Factory[parsed.Unit, source.RunnableSource],
	pollableSourceFactory cfact.Factory[parsed.Unit, source.PollableSource],
	mkProcFactory func(time.Duration) cfact.Factory[parsed.Unit, processor.Provider],
	aggrProvFactory cfact.Factory[parsed.Unit, processor.AggregateProvider],
	sinkFactory cfact.Factory[parsed.Unit, processor.Sink],
	locatorFactory cfact.Factory[parsed.Unit, locators.Locator],
	store processor.Store,
	tsdbRegistry TSDBRegistry,
	qRegistry QRegistry,
	timeNow func() time.Time,
) *Parser {
	p := &Parser{
		srcFactory:      NewCoreSourceFactory(sourceFactory, pollableSourceFactory),
		mkProcFactory:   mkProcFactory,
		aggrProvFactory: aggrProvFactory,
		sinkFactory:     sinkFactory,
		locatorFactory:  locatorFactory,
		store:           store,
		tsdbRegistry:    tsdbRegistry,
		qRegistry:       qRegistry,
		timeNow:         timeNow,
	}

	p.Parser = yamlconfig.NewParser(p.parseConfig)

	return p
}

func (p *Parser) parseConfig(cfg Config) (*runner.Runner, error) {
	pSources := p.parseSources(cfg.Sources)

	if pSources.ParseError() != nil {
		return nil, errors.Wrapf(pSources.ParseError(), "failed to parse sources")
	}

	pProcessors := p.parseProcessors(
		cfg.Processors,
		newCoreProcFactory(
			p.mkProcFactory(cfg.TimezoneOffset),
			p.aggrProvFactory,
			cfg.TimezoneOffset,
		),
	)

	if pProcessors.ParseError() != nil {
		return nil, errors.Wrapf(pProcessors.ParseError(), "failed to parse processors")
	}

	pTrigs := p.parseTriggers(cfg.Triggers)
	if pTrigs.ParseError() != nil {
		return nil, errors.Wrapf(pTrigs.ParseError(), "failed to parse triggers")
	}

	pSinks := p.parseSinks(cfg.Sinks)
	if pSinks.ParseError() != nil {
		return nil, errors.Wrapf(pSinks.ParseError(), "failed to parse sinks")
	}

	var pLocationInjector parsed.Value[locators.Locator, processor.Provider]
	var pLocator parsed.Value[parsed.Unit, locators.Locator]
	var locationInjector processor.Provider

	if cfg.LocationInjectorConfig.Val.Enabled {
		pLocationInjector, pLocator = p.parseLocationInjector(cfg.LocationInjectorConfig)

		if pLocationInjector.ParseError() != nil {
			return nil, errors.Wrapf(pLocationInjector.ParseError(), "failed to validate location injector")
		}

		if pLocator.ParseError() != nil {
			return nil, errors.Wrapf(pLocator.ParseError(), "failed to validate locator")
		}
	}

	// build

	sources, err := pSources.Build(parsed.U)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to build sources")
	}

	triggers, err := pTrigs.Build(sources)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to build triggers")
	}

	processors, err := pProcessors.Build(parsed.U)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to build processors")
	}

	sinks, err := pSinks.Build(parsed.U)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to build sinks")
	}

	if cfg.LocationInjectorConfig.Val.Enabled {
		locator, err := pLocator.Build(parsed.U)
		if err != nil {
			return nil, errors.Wrapf(err, "failed to build locator")
		}

		locationInjector, err = pLocationInjector.Build(locator)
		if err != nil {
			return nil, errors.Wrapf(err, "failed to build location injector")
		}
	}

	procTopo, err := p.finalTopology(
		lo.Values(processors),
		lo.Values(triggers),
		lo.Values(sinks),
		locationInjector,
	)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to construct processor topology")
	}

	multiSource := source.NewMultiplexer(
		lo.MapValues(
			sources,
			func(v *source.SupervisedSource, _ string) source.RunnableSource {
				return v
			},
		),
	)

	rootProc, _, err := procTopo.NewProcessor(
		processor.NewContext(p.store).
			WithSchema(multiSource.OutputChannels()),
	)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to build processor topology")
	}

	return runner.NewWithTimeNow(multiSource, rootProc, p.timeNow), nil
}

func (p *Parser) parseSources(
	srcCfgs []WYN[SourceConfig],
) parsed.Value[parsed.Unit, map[string]*source.SupervisedSource] {
	return ParseMapFromList(
		srcCfgs,
		"source",
		func(srcCfg SourceConfig, ec *ErrorContext) (
			parsed.Value[parsed.Unit, *source.SupervisedSource], string,
		) {
			psrc := p.srcFactory.
				Make(srcCfg.Kind, srcCfg.Options)

			pctrl := parsed.
				Map(psrc, func(src source.RunnableSource) (*source.SupervisedSource, error) {
					return source.NewSupervisedSource(src, !srcCfg.ManualStart, srcCfg.Name), nil
				})

			return pctrl, srcCfg.Name
		},
	)
}

func (p *Parser) parseProcessors(
	procCfgs []WYN[NamedProcessorConfig],
	procFact cfact.Factory[parsed.Unit, processor.Provider],
) parsed.Value[parsed.Unit, map[string]processor.Provider] {
	return ParseMapFromList(
		procCfgs,
		"processor",
		func(procCfg NamedProcessorConfig, ec *ErrorContext) (
			parsed.Value[parsed.Unit, processor.Provider], string,
		) {
			pprov := procFact.Make(procCfg.Kind, procCfg.Options)

			pprov = parsed.Map(
				pprov,
				func(prov processor.Provider) (processor.Provider, error) {
					return p.pipelineTopology(procCfg.Name, prov, ec), nil
				},
			)

			return pprov, procCfg.Name
		},
	)
}

func (p *Parser) parseSinks(
	sinkCfgs []WYN[SinkConfig],
) parsed.Value[parsed.Unit, map[string]processor.Provider] {
	return ParseMapFromList(
		sinkCfgs,
		"sink",
		func(sinkCfg SinkConfig, ec *ErrorContext) (
			parsed.Value[parsed.Unit, processor.Provider], string,
		) {
			var pPusherSink *parsed.Value[parsed.Unit, processor.Sink]

			if sinkCfg.PushConfig.Enabled {
				pPusherSink = lo.ToPtr(
					p.sinkFactory.Make(sinkCfg.PushConfig.Kind, sinkCfg.PushConfig.Options),
				)
				if pPusherSink.ParseError() != nil {
					return parsed.Err[parsed.Unit, processor.Provider](
						pPusherSink.ParseError(),
					), sinkCfg.Name
				}
			}

			return parsed.Ok(func(parsed.Unit) (processor.Provider, error) {
				var pushP *pushParams
				if pPusherSink != nil {
					pusherSink, err := pPusherSink.Build(parsed.U)
					if err != nil {
						return nil, errors.Wrapf(err, "build pusher sink")
					}
					pushP = &pushParams{
						InnerSink:   pusherSink,
						QueueConfig: sinkCfg.PushConfig.QueueConfig,
					}
				}

				var pullP *pullParams
				if sinkCfg.PullConfig.Enabled {
					pullP = &pullParams{
						DataTTL: sinkCfg.PullConfig.DataTTL,
					}
				}

				return p.sinkTopology(
					sinkCfg.Name,
					sinkCfg.ExportChannels,
					pushP,
					pullP,
					ec,
				)
			}), sinkCfg.Name
		},
	)
}

type ctrlMap = map[string]*source.SupervisedSource

func (p *Parser) parseTriggers(
	trigCfgs []WYN[TriggerConfig],
) parsed.Value[ctrlMap, map[string]processor.Provider] {
	return ParseMapFromList(
		trigCfgs,
		"trigger",
		func(trigCfg TriggerConfig, ec *ErrorContext) (
			parsed.Value[ctrlMap, processor.Provider], string,
		) {
			ptrig := parsed.Map(
				p.parseTrigger(trigCfg),
				func(trig processor.Provider) (processor.Provider, error) {
					return p.triggerTopology(trigCfg.Name, trig, ec), nil
				},
			)

			return ptrig, trigCfg.Name
		},
	)
}

func (p *Parser) parseTrigger(
	trigCfg TriggerConfig,
) parsed.Value[ctrlMap, processor.Provider] {
	return parsed.
		Ok(func(srcs ctrlMap) (processor.Provider, error) {
			foundSrcs, err := resolveTriggerSources(trigCfg.ControlledSources, srcs)
			if err != nil {
				return nil, errors.Wrapf(err, "failed to resolve sources")
			}

			trigProv, err := processor.NewTriggerProvider(processor.TriggerParams{
				ControlledSources: foundSrcs,
				Channels:          trigCfg.TriggerChannels,
				Duration:          trigCfg.SourceRunDuration,
			})
			if err != nil {
				return nil, errors.Wrapf(err, "failed to build provider")
			}

			return trigProv, nil
		})
}

func (p *Parser) parseLocationInjector(
	injectorOptions WYN[LocationInjectorConfig],
) (
	parsed.Value[locators.Locator, processor.Provider],
	parsed.Value[parsed.Unit, locators.Locator],
) {
	var pInjector parsed.Value[locators.Locator, processor.Provider]

	errCtx := ErrorContextFromNode("location_injector", injectorOptions.N)

	if err := injectorOptions.Val.Validate(); err != nil {
		pInjector = parsed.Err[locators.Locator, processor.Provider](
			errors.Wrap(err, "validation failed"),
		)
	} else {
		pInjector = parsed.Ok(
			func(loc locators.Locator) (processor.Provider, error) {
				opts := injectorOptions.Val

				return locator.NewLocationInjectorProvider(
					locator.LocationInjectorConfig{
						Locator:     loc,
						LatChannel:  opts.OutChannelLat,
						LonChannel:  opts.OutChannelLong,
						FailOnError: opts.FailOnError,
						FallbackLocation: locators.LocationInfo{
							Latitude:  opts.FallbackLocation.Latitude,
							Longitude: opts.FallbackLocation.Longitude,
						},
					},
				)
			},
		)
	}

	pLocator := p.locatorFactory.Make(
		injectorOptions.Val.LocatorKind,
		injectorOptions.Val.LocatorOptions,
	)

	return pInjector.MapErrs(AddErrorContext(errCtx)),
		pLocator.MapErrs(AddErrorContext(errCtx))
}

func resolveTriggerSources(needed []string, srcs ctrlMap) ([]processor.SourceController, error) {
	foundSrcs := []processor.SourceController{}
	missingSrcs := []string{}
	autorunSources := []string{}
	for _, srcName := range needed {
		src, ok := srcs[srcName]
		if ok {
			if src.IsAutorun() {
				autorunSources = append(autorunSources, srcName)
			} else {
				foundSrcs = append(foundSrcs, src)
			}
		} else {
			missingSrcs = append(missingSrcs, srcName)
		}
	}

	if len(missingSrcs) > 0 {
		return nil, fmt.Errorf("missing sources: %v", missingSrcs)
	}

	if len(autorunSources) > 0 {
		return nil, fmt.Errorf("can't control autorun sources: %v", autorunSources)
	}

	return foundSrcs, nil
}
