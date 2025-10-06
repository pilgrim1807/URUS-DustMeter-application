package config

import (
	"context"
	"time"

	"github.com/pkg/errors"
	"github.com/samber/lo"

	"urus.city/projects/hardware/blinker"
	act "urus.city/projects/hardware/blinker/actions"
	gpioAct "urus.city/projects/hardware/blinker/actions/gpio"
	"urus.city/projects/hardware/blinker/sink"
	"urus.city/projects/hardware/common/yamlconfig"
	ecfg "urus.city/projects/hardware/engine/config"
	cfact "urus.city/projects/hardware/engine/config/factory"
	"urus.city/projects/hardware/engine/config/parsed"
	"urus.city/projects/hardware/engine/processor"
	"urus.city/projects/hardware/engine/processor/store/blackhole"
	"urus.city/projects/hardware/engine/runner"
	"urus.city/projects/hardware/engine/source"
)

// Parser builds sources/processors topology and a Runner from yaml config.
//
// NB: The result also contains a list functins the user of this parser must
// run (and possibly supervise).
type Parser struct {
	yamlconfig.Parser[Config, *ParserResult]

	srcFactory cfact.Factory[parsed.Unit, source.RunnableSource]
	gpio       GPIO

	timeNow func() time.Time

	// stateful part
	runnables []RunnableFn
}

// ParserResult the result resurned by the parser.
//
// NB: you must run all Runnables or it won't work as expected!
type ParserResult struct {
	Runner *runner.Runner

	// Runnables must be used!
	Runnables []RunnableFn
}

// RunnableFn is just a convenient alias for a function which is expected to be
// run until there's either an error or the context cancellation.
type RunnableFn = func(context.Context) error

// NewParser ...
func NewParser(
	sourceFactory cfact.Factory[parsed.Unit, source.RunnableSource],
	gpio GPIO,
) *Parser {
	p := &Parser{
		srcFactory: sourceFactory,
		gpio:       gpio,
	}

	p.Parser = yamlconfig.NewParser(p.parseConfig)

	return p
}

func (p *Parser) parseConfig(cfg Config) (*ParserResult, error) {
	// clean up the state before parsing
	p.runnables = nil

	// parse
	pSources := p.parseSources(cfg.Sources)
	if pSources.ParseError() != nil {
		return nil, errors.Wrapf(pSources.ParseError(), "parse sources")
	}

	pPowerLedSink := p.parsePowerLEDSink(cfg.PowerLED)
	if pPowerLedSink.ParseError() != nil {
		return nil, errors.Wrapf(pPowerLedSink.ParseError(), "parse power LED")
	}

	// build
	sources, err := pSources.Build(parsed.U)
	if err != nil {
		return nil, errors.Wrapf(err, "build sources")
	}

	powerLEDSink, err := pPowerLedSink.Build(parsed.U)
	if err != nil {
		return nil, errors.Wrapf(err, "build power LED sink")
	}

	// now construct the source/processor topology and runner

	multiSource := source.NewMultiplexer(
		lo.MapValues(
			sources,
			func(v *source.SupervisedSource, _ string) source.RunnableSource {
				return v
			},
		),
	)

	// for now all the topology is just one sink processor
	procTopo := powerLEDSink

	procKtx := processor.
		// we're using the blackhole storage, because we don't use any
		// stateful processors
		NewContext(blackhole.New()).
		WithSchema(multiSource.OutputChannels())

	rootProc, _, err := procTopo.NewProcessor(procKtx)
	if err != nil {
		return nil, errors.Wrapf(err, "build processor topology")
	}

	return &ParserResult{
		Runner:    runner.New(multiSource, rootProc),
		Runnables: p.runnables,
	}, nil
}

func (p *Parser) parseSources(
	srcCfgs []ecfg.WYN[ecfg.SourceConfig],
) parsed.Value[parsed.Unit, map[string]*source.SupervisedSource] {
	return ecfg.ParseMapFromList(
		srcCfgs,
		"source",
		func(srcCfg ecfg.SourceConfig, ec *ecfg.ErrorContext) (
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

func (p *Parser) parsePowerLEDSink(
	cfg ecfg.WYN[PowerLEDConfig],
) parsed.Value[parsed.Unit, processor.Provider] {
	ec := ecfg.ErrorContextFromNode("power_led", cfg.N)
	wrapEC := ecfg.AddErrorContext(ec)

	if err := validate(cfg.Val); err != nil {
		return parsed.Err[parsed.Unit, processor.Provider](wrapEC(err))
	}

	gpioOutput, err := p.gpio.GetOutput(cfg.Val.GPIOOuptputName)
	if err != nil {
		return parsed.Err[parsed.Unit, processor.Provider](
			wrapEC(errors.Wrapf(err, "get GPIO output '%v'", cfg.Val.GPIOOuptputName)),
		)
	}

	return parsed.Ok(func(parsed.Unit) (processor.Provider, error) {
		bl := blinker.New(
			act.NewActionReceiver(gpioAct.NewSwitcher(gpioOutput)),
			blinker.PowerLEDCases(),
		)

		p.runnables = append(p.runnables, func(ctx context.Context) error {
			err := bl.Run(ctx)
			return wrapEC(errors.Wrapf(err, "run power led blinker"))
		})

		s, err := sink.NewPowerLED(sink.PowerLEDParams{
			Blinker:           bl,
			ExpPowerChannel:   cfg.Val.ExtPowerChannel,
			LowBatteryChannel: cfg.Val.LowBatteryChannel,
		})
		if err != nil {
			return nil, wrapEC(err)
		}

		proc := processor.AddErrorContext(
			processor.NewSinkProvider(s),
			ec,
		)

		return proc, nil
	})
}

type validatable interface {
	Validate() error
}

func validate(v validatable) error {
	return errors.Wrapf(v.Validate(), "validation failed")
}
