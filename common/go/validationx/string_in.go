package validationx

import (
	"fmt"
	"strings"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/samber/lo"
)

// StringIn returns a validation rule that checks if a string can be found in
// the given list of strings. It can be case sensitive or not.
// An empty value is considered valid. Use the Required rule to make sure a value is not empty.
func StringIn[S ~string](caseSensitive bool, allowed ...S) validation.StringRule {
	return validation.NewStringRuleWithError(
		func(x string) bool {
			allowedS := lo.Map(allowed, func(s S, _ int) string {
				if !caseSensitive {
					return strings.ToLower(string(s))
				}
				return string(s)
			})
			if !caseSensitive {
				x = strings.ToLower(x)
			}
			return lo.Contains(allowedS, x)
		},
		validation.NewError(
			validation.ErrInInvalid.Code(),
			fmt.Sprintf("is not among the allowed values: %v", allowed),
		),
	)
}
