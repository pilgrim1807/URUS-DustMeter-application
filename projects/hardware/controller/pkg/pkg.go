package pkg

import "context"

// Package ...
type Package interface {
	Version() (string, error)
	Validate() error
	Install(ctx context.Context) error
}
