package validationx

import validation "github.com/go-ozzo/ozzo-validation/v4"

// FlattenFieldRules concatenates multiple slices with field validation rules (hello, golang)
func FlattenFieldRules(frss ...[]*validation.FieldRules) []*validation.FieldRules {
	res := []*validation.FieldRules{}
	for _, frs := range frss {
		res = append(res, frs...)
	}
	return res
}
