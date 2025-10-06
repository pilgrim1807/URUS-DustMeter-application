//go:build linux

package gpio

import (
	"github.com/warthog618/gpiod"
)

// Provider is a wrapper around gpiod.
type Provider interface {
	RequestLine(chip string, offset int, options ...gpiod.LineReqOption) (Line, error)
}

// Line is a wrapper around gpiod.Line.
type Line interface {
	UapiAbiVersion() int
	Chip() string
	Offset() int
	Info() (gpiod.LineInfo, error)
	Value() (int, error)
	SetValue(int) error
	Close() error
}

type provider struct{}

// NewProvider ...
func NewProvider() Provider {
	return &provider{}
}

// RequestLine ...
func (g *provider) RequestLine(chip string, offset int, options ...gpiod.LineReqOption) (Line, error) {
	return gpiod.RequestLine(chip, offset, options...)
}
