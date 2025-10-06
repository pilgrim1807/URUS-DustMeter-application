package test_utils

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/stretchr/testify/require"
)

// ErrorMatcher is a common interface for all error matching helpers
type ErrorMatcher interface {
	Match(TestingT, error)
}

// TestingT is an interface wrapper around *testing.T
type TestingT interface {
	Errorf(format string, args ...interface{})
	FailNow()
}

// FieldValidationErrorsMatcher is helper that matches validation errors by field name and error code
type FieldValidationErrorsMatcher struct {
	fields []singleFieldMatcherParams
}

var _ ErrorMatcher = (*FieldValidationErrorsMatcher)(nil)

type singleFieldMatcherParams struct {
	fieldName string
	code      string
}

// ExpectFieldValidationErrors constructs a new FieldValidationErrorsMatcher
func ExpectFieldValidationErrors() *FieldValidationErrorsMatcher {
	return &FieldValidationErrorsMatcher{}
}

// Present is a builder-like method which adds a field error expectation
func (m *FieldValidationErrorsMatcher) Present(fieldName string) *FieldValidationErrorsMatcher {
	return m.addField(singleFieldMatcherParams{
		fieldName: fieldName,
	})
}

// PresentWithCode is a builder-like method which adds a field error expectation with a specific code
func (m *FieldValidationErrorsMatcher) PresentWithCode(fieldName, code string) *FieldValidationErrorsMatcher {
	return m.addField(singleFieldMatcherParams{
		fieldName: fieldName,
		code:      code,
	})
}

func (m *FieldValidationErrorsMatcher) addField(f singleFieldMatcherParams) *FieldValidationErrorsMatcher {
	m.fields = append(m.fields, f)
	return m
}

// Match implements ErrorMatcher interface
func (m *FieldValidationErrorsMatcher) Match(t TestingT, err error) {
	r := require.New(t)

	r.IsType(validation.Errors{}, err)
	errs := err.(validation.Errors)
	errs = flattenErrs(errs)

	presentKeys := []string{}
	for k := range errs {
		presentKeys = append(presentKeys, k)
	}

	for _, fm := range m.fields {
		err, ok := errs[fm.fieldName]
		if !ok {
			r.Failf(
				"expected errors to have the key but it didn't",
				"missing key: %s; present keys: %+v",
				fm.fieldName,
				presentKeys,
			)
		}

		r.IsType(validation.ErrorObject{}, err, "error for '%s' is not ErrorObject: %T", fm.fieldName, err)
		errObj := err.(validation.ErrorObject)

		if fm.code != "" {
			r.Equal(fm.code, errObj.Code(), "error for '%s' has the wrong code", fm.fieldName)
		}
	}

	extraKeys := []string{}
	for _, k := range presentKeys {
		found := false
		for _, fm := range m.fields {
			if k == fm.fieldName {
				found = true
				break
			}
		}

		if !found {
			extraKeys = append(extraKeys, k)
		}
	}

	if len(extraKeys) > 0 {
		r.Failf(
			"unexpected fields with errors",
			"keys are not expected, but present: %+v",
			extraKeys,
		)
	}
}

func flattenErrs(errs validation.Errors) validation.Errors {
	return flattenErrsPrefixed(errs, "")
}

func flattenErrsPrefixed(errs validation.Errors, prefix string) validation.Errors {
	join := func(pref, k string) string {
		if pref != "" {
			return pref + "." + k
		}
		return k
	}

	res := validation.Errors{}
	for k, v := range errs {
		if innerErrs, ok := v.(validation.Errors); ok {
			innerFlat := flattenErrsPrefixed(innerErrs, join(prefix, k))
			for ik, iv := range innerFlat {
				res[ik] = iv
			}
		} else {
			res[join(prefix, k)] = v
		}
	}

	return res
}
