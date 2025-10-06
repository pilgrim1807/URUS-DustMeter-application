package yamlconfig

import (
	"os"

	"github.com/pkg/errors"
	"github.com/samber/lo"
	"gopkg.in/yaml.v3"
)

// Parser a utility wrapper with a set of yaml parsing related helper methods.
type Parser[CFG, RES any] func(CFG) (RES, error)

// NewParser creates the Parser.
func NewParser[CFG, RES any](fn func(CFG) (RES, error)) Parser[CFG, RES] {
	return Parser[CFG, RES](fn)
}

// NewIdentityParser creates the Identity Parser (with id as the mapping function).
func NewIdentityParser[CFG any]() Parser[CFG, CFG] {
	return Parser[CFG, CFG](
		func(c CFG) (CFG, error) {
			return c, nil
		},
	)
}

// ParseYAMLFromFile parses config from a YAML file.
func (p Parser[CFG, RES]) ParseYAMLFromFile(filename string) (RES, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return lo.Empty[RES](), errors.Wrapf(err, "read file: %v", filename)
	}

	return p.ParseYAML(data)
}

// ParseYAML parses config from a slice of bytes.
func (p Parser[CFG, RES]) ParseYAML(data []byte) (RES, error) {
	node := yaml.Node{}

	err := yaml.Unmarshal(data, &node)
	if err != nil {
		return lo.Empty[RES](), errors.Wrapf(err, "unmarshal yaml")
	}

	return p.ParseYAMLFromNode(node)
}

// ParseYAMLFromNode parses config from a YAML node.
func (p Parser[CFG, RES]) ParseYAMLFromNode(n yaml.Node) (RES, error) {
	cfg, err := DecodeStrict[CFG](n)
	if err != nil {
		return lo.Empty[RES](), errors.Wrapf(err, "decode yaml node")
	}

	res, err := p(cfg)
	if err != nil {
		return lo.Empty[RES](), errors.Wrapf(err, "parse config")
	}

	return res, nil
}
