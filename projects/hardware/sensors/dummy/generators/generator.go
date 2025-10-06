package generators

import "context"

// Generator ...
type Generator interface {
	Generate(context.Context) (float64, error)
}
