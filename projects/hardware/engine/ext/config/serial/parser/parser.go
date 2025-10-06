package parser

import (
	"github.com/pkg/errors"

	"urus.city/projects/hardware/common/adapters/serial"
	"urus.city/projects/hardware/common/yamlconfig"
	"urus.city/projects/hardware/engine/config"
	"urus.city/projects/hardware/engine/config/parsed"
)

// Parser is a parser for serial ports config
type Parser struct {
	yamlconfig.Parser[Config, PortMap]

	makeSerialPort serialPortCreatorFn
}

// PortMap is a map containing parsed serial ports
type PortMap = map[string]serial.Serial

type serialPortCreatorFn func(cfg serial.Config) (serial.Serial, error)

// NewParser creates new serial ports config parser
func NewParser() *Parser {
	return newParserWithSerialPortCreator(serial.New)
}

func newParserWithSerialPortCreator(creator serialPortCreatorFn) *Parser {
	p := &Parser{
		makeSerialPort: creator,
	}

	p.Parser = yamlconfig.NewParser(func(cfg Config) (PortMap, error) {
		pcs := p.parseConfig(cfg)
		if pcs.ParseError() != nil {
			return nil, errors.Wrapf(pcs.ParseError(), "parse")
		}

		res, err := pcs.Build(parsed.U)
		if err != nil {
			return nil, errors.Wrapf(err, "build")
		}

		return res, nil
	})

	return p
}

func (p *Parser) parseConfig(cfg Config) parsed.Value[parsed.Unit, PortMap] {
	return config.ParseMapFromList(
		cfg,
		"port",
		func(pc PortConfig, ec *config.ErrorContext) (
			parsed.Value[parsed.Unit, serial.Serial], string,
		) {
			return parsed.Ok(
				func(parsed.Unit) (serial.Serial, error) {
					return p.makeSerialPort(serial.Config{
						PortName:    pc.Device,
						BaudRate:    pc.BaudRate,
						DataBits:    pc.DataBits,
						StopBits:    pc.StopBits,
						ParityMode:  pc.ParityMode,
						ReadTimeout: pc.ReadTimeout,
					})
				},
			), pc.Name
		},
	)
}
