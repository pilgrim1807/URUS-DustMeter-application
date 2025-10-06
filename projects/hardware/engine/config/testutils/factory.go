package testutils

import (
	"os"
	"path"
	"testing"

	"github.com/pkg/errors"
	"github.com/samber/lo"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	vtu "urus.city/projects/hardware/common/go/validationx/test_utils"
	cfact "urus.city/projects/hardware/engine/config/factory"
)

// FactoryTester is a helper for table-testing various factories.
type FactoryTester[I, R any, CM CreatorMock] struct {
	TestDataPath  string
	MkFactory     func(CM) cfact.Factory[I, R]
	MkCreatorMock func() CM
}

// FactoryTesterCase ...
type FactoryTesterCase[I any] struct {
	Name string

	Kind string
	File string

	CreatorOn      string
	CreatorExpArgs []any
	CreatorReturn  []any

	Env I

	ExpRes   any
	ExpError vtu.ErrorMatcher
}

// CreatorMock ...
type CreatorMock interface {
	On(methodName string, arguments ...any) *mock.Call
	AssertExpectations(t mock.TestingT) bool
}

// TestCases ...
func (ft *FactoryTester[I, R, CM]) TestCases(t *testing.T, cases []FactoryTesterCase[I]) {
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			r := require.New(t)

			pcM := ft.MkCreatorMock()
			defer pcM.AssertExpectations(t)

			f := ft.MkFactory(pcM)

			pres := f.Make(tc.Kind, YamlNodeFromFile(path.Join(ft.TestDataPath, tc.File)))

			if tc.ExpError == nil {
				r.NoError(pres.ParseError())
			} else {
				r.Error(pres.ParseError())
				tc.ExpError.Match(t, errors.Cause(pres.ParseError()))
				return
			}

			if len(tc.CreatorOn) > 0 {
				pcM.
					On(tc.CreatorOn, tc.CreatorExpArgs...).
					Return(tc.CreatorReturn...)
			}

			res, err := pres.Build(tc.Env)
			r.NoError(err)

			r.Equal(tc.ExpRes, res)
		})
	}
}

// YamlNodeFromFile reads file and returns yaml.Node for parsing.
// Panics if file is not a valid yaml.
func YamlNodeFromFile(filename string) yaml.Node {
	res := yaml.Node{}

	bs := lo.Must(os.ReadFile(filename))
	lo.Must0(yaml.Unmarshal(bs, &res))

	return res
}
