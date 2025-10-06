package config

import (
	"github.com/pkg/errors"

	"urus.city/projects/hardware/common/yamlconfig"
	"urus.city/projects/hardware/deviceproxy/devices"
	"urus.city/projects/hardware/engine/config"
	cfact "urus.city/projects/hardware/engine/config/factory"
	"urus.city/projects/hardware/engine/config/parsed"
	"urus.city/projects/hardware/engine/source"
)

// Parser is used to parse the device proxy config.
// For now, it simply parses a map of named pollable devices using a pollable
// source factory (the pollable sources are wrapped with the PollableDevice
// adapted and returned as a map from name to PollableDevice).
type Parser struct {
	yamlconfig.Parser[Config, ParserResult]

	srcFactory cfact.Factory[parsed.Unit, source.PollableSource]
}

// ParserResult ...
type ParserResult = map[string]devices.PollableDevice

// NewParser creates the Parser.
func NewParser(sourceFactory cfact.Factory[parsed.Unit, source.PollableSource]) *Parser {
	p := &Parser{
		srcFactory: sourceFactory,
	}

	p.Parser = yamlconfig.NewParser(func(cfg Config) (ParserResult, error) {
		sources := p.parseConfig(cfg)
		if sources.ParseError() != nil {
			return nil, errors.Wrapf(sources.ParseError(), "parse")
		}

		res, err := sources.Build(parsed.U)
		if err != nil {
			return nil, errors.Wrapf(err, "build")
		}

		return res, nil
	})

	return p
}

func (p *Parser) parseConfig(cfg Config) parsed.Value[parsed.Unit, map[string]devices.PollableDevice] {
	return config.ParseMapFromList(
		cfg.PollableDevices,
		"pollable_device",
		func(deviceCfg config.PollableSourceConfig, ec *config.ErrorContext) (
			parsed.Value[parsed.Unit, devices.PollableDevice], string,
		) {
			src := p.srcFactory.Make(deviceCfg.Kind, deviceCfg.Options)
			dev := parsed.Map(src, func(src source.PollableSource) (devices.PollableDevice, error) {
				return devices.NewPollableSourceDevice(src), nil
			})

			return dev, deviceCfg.Name
		},
	)
}
