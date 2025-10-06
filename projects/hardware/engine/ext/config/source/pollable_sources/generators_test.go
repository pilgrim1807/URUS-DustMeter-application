package pollable_sources

import (
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/engine/config/parsed"
	"urus.city/projects/hardware/engine/ext/config/source/sensor/dummy"
	"urus.city/projects/hardware/engine/source"
)

func TestNewStaticGeneratorFactoryFn(t *testing.T) {
	r := require.New(t)
	mockCtrl := gomock.NewController(t)
	srcM := NewMockPollableSource(mockCtrl)

	factFn := NewStaticGeneratorFactoryFn(func(params dummy.StaticConfig) (source.PollableSource, error) {
		r.Equal(dummy.StaticConfig{
			Channel: "ch",
			Value:   123,
		}, params)
		return srcM, nil
	})
	pSrc := factFn(dummy.StaticConfig{
		Channel: "ch",
		Value:   123,
	})
	r.NoError(pSrc.ParseError())

	src, err := pSrc.Build(parsed.U)
	r.NoError(err)
	r.Equal(srcM, src)
}
