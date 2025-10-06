package main

import (
	"testing"

	"github.com/pkg/errors"
	"github.com/stretchr/testify/require"

	vtu "urus.city/common/go/validationx/test_utils"
)

// NB: the successful case is tested in the integration test
// (see common/bazel/rules/k8s/configmap:configmap_test)

func TestCompilerParamsValidation(t *testing.T) {
	cases := []struct {
		name string

		in       compileParams
		expError vtu.ErrorMatcher
	}{
		{
			name: "all wrong",

			in: compileParams{},

			expError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("K8sName", "validation_required").
				PresentWithCode("K8sNamespace", "validation_required").
				PresentWithCode("InputsMap", "validation_required").
				PresentWithCode("OutputFile", "validation_required"),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			err := compile(tc.in)

			if tc.expError == nil {
				r.NoError(err)
			} else {
				r.Error(err)
				tc.expError.Match(t, errors.Cause(err))
			}
		})
	}
}
