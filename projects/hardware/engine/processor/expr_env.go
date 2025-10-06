package processor

import (
	"github.com/samber/lo"
	"golang.org/x/exp/maps"

	"urus.city/projects/hardware/engine/data"
)

const (
	exprEnvTimeField     = "time"
	exprEnvChanDataField = "ch"
)

// ExprEnv represents expression execution environment.
//
// By convention, it must contain at least the following fields:
//   - `time` - timestamp in milliseconds (float64)
//   - `ch` -  values by channel name (map[string]float64)
type ExprEnv map[string]any

// NewExprEnv returns an env with the conventional keys set to zero values.
// It can be used for type checking expressions. Later, when you want to
// execute an expression against it, don't forget to call `SetData` first.
func NewExprEnv() ExprEnv {
	return ExprEnv{
		exprEnvTimeField:     0.0,
		exprEnvChanDataField: data.Values{},
	}
}

// SetData sets the conventional fields from an immutable data object.
func (env ExprEnv) SetData(d *data.ImmutableData) {
	env[exprEnvTimeField] = d.TimestampMS().Float64()
	env[exprEnvChanDataField] = d.Values().ToMutable()
}

// Merge merges the env with another env. The original object is not mutated.
// Keys from the `other` env overwrite keys from the original env.
func (env ExprEnv) Merge(other ExprEnv) ExprEnv {
	return lo.Assign(env, other)
}

// Clone clones the env object.
func (env ExprEnv) Clone() ExprEnv {
	return maps.Clone(env)
}
