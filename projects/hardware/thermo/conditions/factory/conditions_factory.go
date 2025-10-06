package factory

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"

	"urus.city/projects/hardware/engine/config/parsed"
	"urus.city/projects/hardware/thermo/conditions"
)

// NewConditionFactory creates condition factory.
func NewConditionFactory() Factory[ConditionParams, parsed.Unit, conditions.Condition] {
	fact := MapFactory[ConditionParams, parsed.Unit, conditions.Condition]{
		"lt":  LessFactoryFn,
		"lte": LessOrEqualFactoryFn,
		"gt":  GreaterFactoryFn,
		"gte": GreaterOrEqualFactoryFn,
		"eq":  EqualFactoryFn,
		"neq": NotEqualFactoryFn,
	}

	return fact
}

// ConditionParams contains settings to be passed to condition factory.
type ConditionParams struct {
	// Threshold is a threshold value to be checked by condition.
	// Optional.
	Threshold float64
	// Channel is the name of a channel from which condition must take data to compare
	// with threshold value.
	// Required.
	Channel string
	// Required is a flag that marks condition as required.
	// If ture then condition always returns false on check if configured data channel is not available.
	// If false then condition always returns true on check if configured data channel is not available.
	Required bool
}

// Validate ...
func (p ConditionParams) Validate() error {
	return validation.ValidateStruct(p,
		validation.Field(&p.Channel, validation.Required),
	)
}

// EqualFactoryFn creates a condition checking that passed value is equal to configured threshold.
func EqualFactoryFn(params ConditionParams) parsed.Value[parsed.Unit, conditions.Condition] {
	return parsed.Ok(
		func(parsed.Unit) (conditions.Condition, error) {
			return conditions.Channel(
				params.Channel,
				params.Required,
				func(val float64) bool {
					return val == params.Threshold
				},
			), nil
		},
	)
}

// LessFactoryFn creates a condition checking that passed value is less then configured threshold.
func LessFactoryFn(params ConditionParams) parsed.Value[parsed.Unit, conditions.Condition] {
	return parsed.Ok(
		func(parsed.Unit) (conditions.Condition, error) {
			return conditions.Channel(
				params.Channel,
				params.Required,
				func(val float64) bool {
					return val < params.Threshold
				},
			), nil
		},
	)
}

// LessOrEqualFactoryFn creates a condition that checks that passed value is less or equal to configured threshold.
func LessOrEqualFactoryFn(params ConditionParams) parsed.Value[parsed.Unit, conditions.Condition] {
	return parsed.Ok(
		func(parsed.Unit) (conditions.Condition, error) {
			return conditions.Channel(
				params.Channel,
				params.Required,
				func(val float64) bool {
					return val <= params.Threshold
				},
			), nil
		},
	)
}

// GreaterFactoryFn creates a condition that checks that passed value is greater then configured threshold.
func GreaterFactoryFn(params ConditionParams) parsed.Value[parsed.Unit, conditions.Condition] {
	return parsed.Ok(
		func(parsed.Unit) (conditions.Condition, error) {
			return conditions.Channel(
				params.Channel,
				params.Required,
				func(val float64) bool {
					return val > params.Threshold
				},
			), nil
		},
	)
}

// GreaterOrEqualFactoryFn creates a condition that checks that passed value is greater or equal then configured threshold.
func GreaterOrEqualFactoryFn(params ConditionParams) parsed.Value[parsed.Unit, conditions.Condition] {
	return parsed.Ok(
		func(parsed.Unit) (conditions.Condition, error) {
			return conditions.Channel(
				params.Channel,
				params.Required,
				func(val float64) bool {
					return val >= params.Threshold
				},
			), nil
		},
	)
}

// NotEqualFactoryFn creates a condition that checks that passed value is not equal to configured threshold.
func NotEqualFactoryFn(params ConditionParams) parsed.Value[parsed.Unit, conditions.Condition] {
	return parsed.Ok(
		func(parsed.Unit) (conditions.Condition, error) {
			return conditions.Channel(
				params.Channel,
				params.Required,
				func(val float64) bool {
					return val != params.Threshold
				},
			), nil
		},
	)
}
