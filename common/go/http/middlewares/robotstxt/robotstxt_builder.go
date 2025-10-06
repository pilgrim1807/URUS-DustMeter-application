package robotstxt

import (
	"fmt"
	"strings"
)

// Builder implements a builder for easy composing of robots.txt files
type Builder struct {
	rules []string
}

// NewBuilder creates new instance of *RobotsTxtBuilder
func NewBuilder() Builder {
	return Builder{}
}

// Allow adds allow rules
func (b Builder) Allow(ua string, paths ...string) Builder {
	var block []string
	block = append(block, fmt.Sprintf("User-Agent: %s", ua))
	for _, path := range paths {
		block = append(block, fmt.Sprintf("Allow: %s", path))
	}

	b.rules = append(b.rules, strings.Join(block, "\n"))
	return b
}

// Deny adds disallow rules
func (b Builder) Deny(ua string, paths ...string) Builder {
	var block []string
	block = append(block, fmt.Sprintf("User-Agent: %s", ua))
	for _, path := range paths {
		block = append(block, fmt.Sprintf("Disallow: %s", path))
	}

	b.rules = append(b.rules, strings.Join(block, "\n"))
	return b
}

// String returns a string representation of robots.txt contents
func (b Builder) String() string {
	return strings.Join(b.rules, "\n\n")
}

// Bytes returns a []byte representation of robots.txt contents
func (b Builder) Bytes() []byte {
	return []byte(b.String())
}
