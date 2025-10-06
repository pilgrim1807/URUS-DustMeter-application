package errctx

import (
	"fmt"
	"testing"

	"github.com/pkg/errors"
	"github.com/samber/lo"
	"github.com/stretchr/testify/require"
)

type testErrCtx struct {
	SomeInfo string
}

func TestErrctx(t *testing.T) {
	cases := []struct {
		name string

		in       error
		expSpans []testSpan[testErrCtx]
	}{
		{
			name: "nil error",

			in: nil,

			expSpans: []testSpan[testErrCtx]{},
		},
		{
			name: "raw error, no context",

			in: fmt.Errorf("innermost"),

			expSpans: []testSpan[testErrCtx]{
				{
					Error: "innermost",
				},
			},
		},
		{
			name: "one error wrapped with context",

			in: AddContext(
				fmt.Errorf("innermost"),
				testErrCtx{"ctx1"},
			),

			expSpans: []testSpan[testErrCtx]{
				{
					Error:   "innermost",
					Context: testErrCtx{"ctx1"},
				},
			},
		},
		{
			name: "simple error chain",

			in: errors.Wrapf(
				AddContext(
					fmt.Errorf("innermost"),
					testErrCtx{"ctx1"},
				),
				"wrap1",
			),

			expSpans: []testSpan[testErrCtx]{
				{
					Error: "wrap1: innermost",
				},
				{
					Error:   "innermost",
					Context: testErrCtx{"ctx1"},
				},
			},
		},
		{
			name: "complicated error chain",

			in: errors.Wrapf(
				AddContext(
					errors.Wrapf(
						AddContext(
							errors.Wrapf(fmt.Errorf("innermost"), "wrap0"),
							testErrCtx{"ctx1"},
						),
						"wrap1",
					),
					testErrCtx{"ctx2"},
				),
				"wrap2",
			),

			expSpans: []testSpan[testErrCtx]{
				{
					Error: "wrap2: wrap1: wrap0: innermost",
				},
				{
					Error:   "wrap1: wrap0: innermost",
					Context: testErrCtx{"ctx2"},
				},
				{
					Error:   "wrap0: innermost",
					Context: testErrCtx{"ctx1"},
				},
			},
		},
		{
			name: "chain with no contexts",

			in: errors.Wrapf(
				errors.Wrapf(
					fmt.Errorf("innermost"),
					"wrap1",
				),
				"wrap2",
			),

			expSpans: []testSpan[testErrCtx]{
				{
					Error: "wrap2: wrap1: innermost",
				},
			},
		},
		{
			name: "only specific type of context",

			in: errors.Wrapf(
				AddContext(
					AddContext(
						fmt.Errorf("innermost"),
						"IGNORED STRING CTX",
					),
					testErrCtx{"ctx1"},
				),
				"wrap1",
			),

			expSpans: []testSpan[testErrCtx]{
				{
					Error: "wrap1: innermost",
				},
				{
					Error:   "innermost",
					Context: testErrCtx{"ctx1"},
				},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			res := stringifySpans(SpansByContext[testErrCtx](tc.in))

			r.Equal(tc.expSpans, res)
		})
	}
}

func stringifySpans[T any](ss []ErrorSpan[T]) []testSpan[T] {
	return lo.Map(ss, func(es ErrorSpan[T], _ int) testSpan[T] {
		return testSpan[T]{
			Error:   es.Error.Error(),
			Context: es.Context,
		}
	})
}

type testSpan[T any] struct {
	Error   string
	Context T
}
