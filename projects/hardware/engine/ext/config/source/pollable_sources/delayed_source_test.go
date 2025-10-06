package pollable_sources

import (
	"os"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/samber/lo"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	vtu "urus.city/projects/hardware/common/go/validationx/test_utils"
	cfact "urus.city/projects/hardware/engine/config/factory"
	"urus.city/projects/hardware/engine/config/parsed"
	"urus.city/projects/hardware/engine/source"
)

func TestDelayedSourceConfig(t *testing.T) {
	vtu.RunValidationTests(t, []vtu.TestCase{
		{
			Name: "a-ok",
			In: DelayedSourceConfig{
				Delay: 10 * time.Millisecond,
				InnerSource: InnerSourceConfig{
					Kind: "test_source",
				},
			},
		},
		{
			Name: "empty config",
			In:   DelayedSourceConfig{},
			ExpError: vtu.ExpectFieldValidationErrors().
				PresentWithCode("delay", "validation_required").
				PresentWithCode("source.kind", "validation_required"),
		},
	})
}

func TestDelayedSourceFactoryFn(t *testing.T) {
	r := require.New(t)

	mockCtrl := gomock.NewController(t)

	outerSrc := NewMockPollableSource(mockCtrl)
	innerSrc := NewMockPollableSource(mockCtrl)

	innerFactory := mkTestFactory(r, testSourceConfig{
		TestParam: "blah",
	}, innerSrc)

	factFn := NewDelayedSourceFactoryFn(innerFactory, func(ps source.PollableSource, d time.Duration) (source.PollableSource, error) {
		r.Equal(innerSrc, ps)
		r.Equal(d, 100*time.Millisecond)
		return outerSrc, nil
	})

	// a-ok
	pSrc := factFn(DelayedSourceConfig{
		Delay:       100 * time.Millisecond,
		InnerSource: mkInnerSourceConfig("testdata/inner_source_valid.yaml"),
	})
	r.NoError(pSrc.ParseError())

	src, err := pSrc.Build(parsed.U)
	r.NoError(err)
	r.Equal(outerSrc, src)

	// invalid source
	pSrc = factFn(DelayedSourceConfig{
		Delay:       100 * time.Millisecond,
		InnerSource: mkInnerSourceConfig("testdata/inner_source_invalid.yaml"),
	})
	r.ErrorContains(pSrc.ParseError(), "unknown kind")
}

type testSourceConfig struct {
	TestParam string `yaml:"test_param" json:"test_param"`
}

func (c testSourceConfig) Validate() error {
	return nil
}

func mkTestFactory(r *require.Assertions, expCfg testSourceConfig, outSrc source.PollableSource) cfact.Factory[parsed.Unit, source.PollableSource] {
	return cfact.MapFactory[parsed.Unit, source.PollableSource]{
		"test_source": cfact.MapParams(func(cfg testSourceConfig) parsed.Value[parsed.Unit, source.PollableSource] {
			return parsed.Ok(func(parsed.Unit) (source.PollableSource, error) {
				r.Equal(expCfg, cfg)
				return outSrc, nil
			})
		}),
	}
}

func mkInnerSourceConfig(name string) InnerSourceConfig {
	var cfg InnerSourceConfig
	yaml.Unmarshal(lo.Must(os.ReadFile(name)), &cfg)
	return cfg
}
