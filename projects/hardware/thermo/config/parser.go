package config

import (
	"time"

	"github.com/pkg/errors"
	"github.com/samber/lo"

	"urus.city/projects/hardware/common/yamlconfig"
	"urus.city/projects/hardware/engine/config"
	cfact "urus.city/projects/hardware/engine/config/factory"
	"urus.city/projects/hardware/engine/config/parsed"
	"urus.city/projects/hardware/engine/ext/config/source/sensor/dummy"
	"urus.city/projects/hardware/engine/processor"
	"urus.city/projects/hardware/engine/processor/store/blackhole"
	"urus.city/projects/hardware/engine/runner"
	"urus.city/projects/hardware/engine/source"
	"urus.city/projects/hardware/thermo/conditions"
	"urus.city/projects/hardware/thermo/conditions/factory"
	"urus.city/projects/hardware/thermo/heater"
	"urus.city/projects/hardware/thermo/sink"
)

const (
	defaultDataTimeout  = 10 * time.Minute
	defaultTickInterval = 60 * time.Second
)

// Parser used to parse a config for the thermo service.
type Parser struct {
	yamlconfig.Parser[Config, *ParseResult]
	gpio GPIO

	heater *heater.Heater

	srcFactory       cfact.Factory[parsed.Unit, source.RunnableSource]
	conditionFactory factory.Factory[factory.ConditionParams, parsed.Unit, conditions.Condition]
}

// ParseResult ...
type ParseResult struct {
	Runner *runner.Runner
	Heater Heater
}

// NewParser creates a the config parser for the thermo service.
func NewParser(
	srcFactory cfact.Factory[parsed.Unit, source.RunnableSource],
	conditionFactory factory.Factory[factory.ConditionParams, parsed.Unit, conditions.Condition],
	gpio GPIO,
) *Parser {
	p := &Parser{
		srcFactory:       srcFactory,
		conditionFactory: conditionFactory,
		gpio:             gpio,
	}
	p.Parser = yamlconfig.NewParser(p.parseConfig)
	return p
}

func (p *Parser) parseConfig(cfg Config) (*ParseResult, error) {
	p.heater = nil

	pSources := p.parseSources(cfg.TemperatureSources)
	if pSources.ParseError() != nil {
		return nil, errors.Wrapf(pSources.ParseError(), "parse sources")
	}

	pHeater := p.parseHeater(cfg.HeaterConfig)
	if pHeater.ParseError() != nil {
		return nil, errors.Wrapf(pHeater.ParseError(), "parse heater")
	}

	sources, err := pSources.Build(parsed.U)
	if err != nil {
		return nil, errors.Wrap(err, "build sources")
	}

	heaterSink, err := pHeater.Build(parsed.U)
	if err != nil {
		return nil, errors.Wrap(err, "build sink")
	}

	tickGenerator, err := dummy.NewStaticGenerator(
		dummy.StaticConfig{
			Channel: "value",
			Value:   1,
		},
	)
	if err != nil {
		return nil, errors.Wrap(err, "create tick generator")
	}

	tickInterval := defaultTickInterval
	if cfg.DataWatchdogTickInterval > 0 {
		tickInterval = cfg.DataWatchdogTickInterval
	}

	internalSources, err := source.NewPoller(
		map[string]source.PollableSource{
			"$ticker": tickGenerator,
		},
		tickInterval,
		true,
	)
	if err != nil {
		return nil, errors.Wrap(err, "new poller")
	}

	runnableSources := lo.MapValues(
		sources,
		func(v *source.SupervisedSource, _ string) source.RunnableSource {
			return v
		},
	)

	runnableSources["$internal"] = internalSources

	multiSource := source.NewMultiplexer(runnableSources)

	procCtx := processor.
		NewContext(blackhole.New()).
		WithSchema(multiSource.OutputChannels())

	rootProc, _, err := heaterSink.NewProcessor(procCtx)
	if err != nil {
		return nil, errors.Wrapf(err, "build processor topology")
	}

	rnr := runner.New(multiSource, rootProc)

	return &ParseResult{
		Runner: rnr,
		Heater: p.heater,
	}, nil
}

func (p *Parser) parseSources(cfg []config.WYN[TemperatureSourceConfig]) parsed.Value[parsed.Unit, map[string]*source.SupervisedSource] {
	return config.ParseMapFromList(
		cfg,
		"source",
		func(srcCfg TemperatureSourceConfig, ex *config.ErrorContext) (
			parsed.Value[parsed.Unit, *source.SupervisedSource], string,
		) {
			psrc := p.srcFactory.Make(srcCfg.Kind, srcCfg.Options)

			pctrl := parsed.Map(
				psrc,
				func(src source.RunnableSource) (*source.SupervisedSource, error) {
					return source.NewSupervisedSource(src, true, srcCfg.Name), nil
				},
			)

			return pctrl, srcCfg.Name
		},
	)
}

func (p *Parser) parseConditions(cfg config.WYN[[]config.WYN[ConditionConfig]]) parsed.Value[parsed.Unit, []conditions.Condition] {
	err := p.validateConditonsList(cfg.Val)
	if err != nil {
		errCtx := config.ErrorContextFromNode("conditions", cfg.N)
		wrapErrCtx := config.AddErrorContext(errCtx)

		return parsed.Err[parsed.Unit, []conditions.Condition](wrapErrCtx(err))
	}

	return config.ParseList(
		cfg.Val,
		"condition",
		func(cCfg ConditionConfig, ex *config.ErrorContext) parsed.Value[parsed.Unit, conditions.Condition] {
			pCondition := p.conditionFactory.Make(cCfg.Condition, factory.ConditionParams{
				Threshold: cCfg.Threshold,
				Channel:   cCfg.Channel,
				Required:  cCfg.Required,
			})

			return pCondition.MapBuildErr(func(err error) error {
				return config.AddErrorContext(ex)(err)
			})
		},
	)
}

func (p *Parser) validateConditonsList(cfg []config.WYN[ConditionConfig]) error {
	for _, x := range cfg {
		if x.Val.Required {
			return nil
		}
	}

	return errors.New("at least one conditions must be configured as required")
}

func (p *Parser) parseHeater(cfg config.WYN[HeaterConfig]) parsed.Value[parsed.Unit, processor.Provider] {
	errCtx := config.ErrorContextFromNode("heater", cfg.N)
	wrapErrCtx := config.AddErrorContext(errCtx)

	scfg := cfg.Val

	if err := scfg.Validate(); err != nil {
		return parsed.Err[parsed.Unit, processor.Provider](wrapErrCtx(err))
	}

	pin, err := p.gpio.GetOutput(scfg.GPIOOutputName)
	if err != nil {
		return parsed.Err[parsed.Unit, processor.Provider](wrapErrCtx(err))
	}

	pContions := p.parseConditions(cfg.Val.Conditions)
	if pContions.ParseError() != nil {
		return parsed.Err[parsed.Unit, processor.Provider](wrapErrCtx(pContions.ParseError()))
	}

	return parsed.Ok(
		func(parsed.Unit) (processor.Provider, error) {
			conds, err := pContions.Build(parsed.U)
			if err != nil {
				return nil, wrapErrCtx(errors.Wrap(err, "build conditions"))
			}

			condition := conditions.And(conds...)

			p.heater, err = heater.New(pin, false)
			if err != nil {
				return nil, wrapErrCtx(errors.Wrap(err, "create heater"))
			}

			timeout := defaultDataTimeout
			if cfg.Val.DataTimeout > 0 {
				timeout = cfg.Val.DataTimeout
			}

			sink := sink.NewSink(p.heater, condition, "$internal/$ticker/value", timeout)

			return processor.AddErrorContext(
				processor.NewSinkProvider(sink),
				errCtx,
			), nil
		},
	)
}
