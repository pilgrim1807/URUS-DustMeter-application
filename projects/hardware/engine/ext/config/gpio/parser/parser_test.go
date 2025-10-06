package parser

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	gomock "github.com/golang/mock/gomock"
	"github.com/samber/lo"
	"github.com/stretchr/testify/suite"
	"gopkg.in/yaml.v3"

	"urus.city/projects/hardware/common/go/errctx"
	"urus.city/projects/hardware/engine/config"
	"urus.city/projects/hardware/wirenboard/gpio"
)

func (s *parserTestSuite) TestParser() {
	cases := []struct {
		name        string
		filename    string
		expInputs   map[string]gpio.Input
		expOutputs  map[string]gpio.Output
		mockCreator func(m *MockioCreator)
		expErr      error
		expErrLine  int
	}{
		{
			name:     "a-ok",
			filename: "gpio_valid.yaml",
			mockCreator: func(m *MockioCreator) {
				m.EXPECT().
					NewIO("gpiochip0", 10).
					Return(testIO("pin10io"))

				m.EXPECT().
					NewIO("gpiochip1", 11).
					Return(testIO("pin11io"))

				m.EXPECT().
					NewFakeIO("gpiochip0", 20, "/asdf/xxx").
					Return(testIO("fakepin20io"))

				m.EXPECT().
					NewFakeIO("gpiochip1", 21, "").
					Return(testIO("fakepin21io"))
			},
			expInputs: map[string]gpio.Input{
				"pin10":     testIO("pin10io"),
				"fakepin20": testIO("fakepin20io"),
			},
			expOutputs: map[string]gpio.Output{
				"pin11":     testIO("pin11io"),
				"fakepin21": testIO("fakepin21io"),
			},
		},
		{
			name:       "duplicate name",
			filename:   "gpio_duplicate_name.yaml",
			expErr:     errors.New("duplicate name"),
			expErrLine: 3,
		},
		{
			name:       "empty config",
			filename:   "gpio_invalid.yaml",
			expErr:     errors.New("validation failed"),
			expErrLine: 1,
		},
		{
			name:       "invalid fake input params",
			filename:   "gpio_invalid_fake_input.yaml",
			expErr:     errors.New("validation failed"),
			expErrLine: 6,
		},
	}

	for _, tc := range cases {
		s.Run(tc.name, func() {
			var (
				r        = s.Require()
				mockCtrl = gomock.NewController(s.T())
			)

			cfg := yaml.Node{}

			yml := lo.Must(os.ReadFile(filepath.Join("testdata/", tc.filename)))
			lo.Must0(yaml.Unmarshal(yml, &cfg))

			creatorM := NewMockioCreator(mockCtrl)

			if tc.mockCreator != nil {
				tc.mockCreator(creatorM)
			}

			parser := newParserWithIOCreator(creatorM)

			ioMap, err := parser.ParseYAMLFromNode(cfg)
			if tc.expErr == nil {
				r.NoError(err)

				for name, expIn := range tc.expInputs {
					inp, err := ioMap.GetInput(name)
					r.NoError(err)
					r.Equal(expIn, inp)
				}

				for name, expOut := range tc.expOutputs {
					inp, err := ioMap.GetOutput(name)
					r.NoError(err)
					r.Equal(expOut, inp)
				}
			} else {
				r.ErrorContains(err, tc.expErr.Error())

				spans := errctx.SpansByContext[*config.ErrorContext](err)
				lastSpan := spans[len(spans)-1]
				r.NotNil(lastSpan.Context)
				r.Equal(tc.expErrLine, lastSpan.Context.Node.Line)
			}
		})
	}
}

type parserTestSuite struct {
	suite.Suite
}

func TestParserTestSuite(t *testing.T) {
	suite.Run(t, &parserTestSuite{})
}

type testIO string

func (io testIO) Read() (bool, error) {
	panic("read not impl")
}

func (io testIO) Write(bool) error {
	panic("write not impl")
}
