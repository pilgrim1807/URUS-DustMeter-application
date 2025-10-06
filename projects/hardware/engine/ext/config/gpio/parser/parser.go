package parser

import (
	"fmt"

	"github.com/pkg/errors"
	"github.com/samber/lo"

	"urus.city/projects/hardware/common/yamlconfig"
	"urus.city/projects/hardware/engine/config"
	"urus.city/projects/hardware/engine/config/parsed"
	"urus.city/projects/hardware/wirenboard/gpio"
)

type gpioPin struct {
	io   gpio.IO
	mode string
}

// GPIO stores the maps of configured gpio inputs and outputs
type GPIO struct {
	inputs  map[string]gpio.Input
	outputs map[string]gpio.Output
}

// GetInput return the named gpio input.
func (io *GPIO) GetInput(name string) (gpio.Input, error) {
	i, ok := io.inputs[name]
	if !ok {
		return nil, errors.Errorf("gpio input `%s` is not configured", name)
	}

	return i, nil
}

// GetOutput returns the named gpio output.
func (io *GPIO) GetOutput(name string) (gpio.Output, error) {
	o, ok := io.outputs[name]
	if !ok {
		return nil, errors.Errorf("gpio output `%s` is not configured", name)
	}

	return o, nil
}

// Parser is the parser used to parse GPIO inputs/outputs configuration.
type Parser struct {
	yamlconfig.Parser[Config, *GPIO]

	ioCreator ioCreator
}

// NewParser creates a new instance of the gpio configuration parser.
func NewParser() *Parser {
	return newParserWithIOCreator(&ioCreatorImpl{})
}

func newParserWithIOCreator(creator ioCreator) *Parser {
	p := &Parser{
		ioCreator: creator,
	}

	p.Parser = yamlconfig.NewParser(func(cfg Config) (*GPIO, error) {
		pcs := p.parseConfig(cfg)
		if pcs.ParseError() != nil {
			return nil, errors.Wrapf(pcs.ParseError(), "parse")
		}

		pins, err := pcs.Build(parsed.U)
		if err != nil {
			return nil, errors.Wrapf(err, "build")
		}

		return &GPIO{
			inputs: lo.MapEntries(
				lo.PickBy(
					pins,
					func(key string, val gpioPin) bool {
						return isInputMode(val.mode)
					},
				),
				func(key string, val gpioPin) (string, gpio.Input) {
					return key, val.io
				},
			),
			outputs: lo.MapEntries(
				lo.PickBy(
					pins,
					func(key string, val gpioPin) bool {
						return isOutputMode(val.mode)
					},
				),
				func(key string, val gpioPin) (string, gpio.Output) {
					return key, val.io
				},
			),
		}, nil
	})

	return p
}

func (p *Parser) parseConfig(cfg Config) parsed.Value[parsed.Unit, map[string]gpioPin] {
	return config.ParseMapFromList(
		cfg,
		"gpio",
		func(ic GPIOConfig, ec *config.ErrorContext) (
			parsed.Value[parsed.Unit, gpioPin], string,
		) {
			return parsed.Ok(
				func(parsed.Unit) (gpioPin, error) {
					var io gpio.IO

					chip := fmt.Sprintf("gpiochip%d", ic.Chip)

					if isFakeMode(ic.Mode) {
						io = p.ioCreator.NewFakeIO(chip, ic.Offset, ic.FakeValueFilename)
					} else {
						io = p.ioCreator.NewIO(chip, ic.Offset)
					}

					return gpioPin{
						io:   io,
						mode: ic.Mode,
					}, nil
				},
			), ic.Name
		},
	)
}
