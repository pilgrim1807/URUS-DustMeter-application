package parser

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"
	yaml "gopkg.in/yaml.v3"

	"urus.city/projects/hardware/common/go/errctx"
	"urus.city/projects/hardware/common/adapters/serial"
	"urus.city/projects/hardware/engine/config"
)

func TestParser(t *testing.T) {
	type testCase struct {
		name       string
		filename   string
		creatorFn  func(r *require.Assertions, expCfg serial.Config) serialPortCreatorFn
		expCfg     serial.Config
		expOut     map[string]serial.Serial
		expErr     error
		expErrLine int
	}

	portM := serial.NewMock()

	tcs := []testCase{
		{
			name:     "a-ok",
			filename: "ports_valid.yaml",
			creatorFn: func(r *require.Assertions, expCfg serial.Config) serialPortCreatorFn {
				return func(cfg serial.Config) (serial.Serial, error) {
					r.Equal(expCfg, cfg)
					return portM, nil
				}
			},
			expCfg: serial.Config{
				PortName:    "/dev/ttyS0",
				BaudRate:    9600,
				DataBits:    8,
				ParityMode:  "none",
				StopBits:    1,
				ReadTimeout: 3 * time.Second,
			},
			expOut: map[string]serial.Serial{
				"ttyS0": portM,
			},
		},
		{
			name:     "validation failed",
			filename: "ports_invalid.yaml",
			creatorFn: func(r *require.Assertions, expCfg serial.Config) serialPortCreatorFn {
				return nil
			},
			expErr:     errors.New("validation failed"),
			expErrLine: 2,
		},
		{
			name:     "create port failed",
			filename: "ports_valid.yaml",
			creatorFn: func(_ *require.Assertions, _ serial.Config) serialPortCreatorFn {
				return func(_ serial.Config) (serial.Serial, error) {
					return nil, errors.New("oops")
				}
			},
			expErr:     errors.New("oops"),
			expErrLine: 2,
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			var cfg struct {
				PortConfig yaml.Node `yaml:"serial_ports"`
			}

			yml := lo.Must(os.ReadFile(filepath.Join("testdata", tc.filename)))
			lo.Must0(yaml.Unmarshal(yml, &cfg))

			parser := newParserWithSerialPortCreator(
				tc.creatorFn(r, tc.expCfg),
			)

			portmap, err := parser.ParseYAMLFromNode(cfg.PortConfig)
			if tc.expErr == nil {
				r.NoError(err)
				r.Equal(tc.expOut, portmap)
			} else {
				r.Error(err)
				r.ErrorContains(err, tc.expErr.Error())

				spans := errctx.SpansByContext[*config.ErrorContext](err)
				lastSpan := spans[len(spans)-1]
				r.NotNil(lastSpan.Context)
				r.Equal(tc.expErrLine, lastSpan.Context.Node.Line)
			}
		})
	}
}
