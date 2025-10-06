package processor

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/engine/data"
)

func TestSinkProcessorProcess(t *testing.T) {
	r := require.New(t)

	sinkM := newSinkMock()
	defer sinkM.AssertExpectations(t)

	p := newSinkProcessor(sinkM)

	ctx := context.Background()

	d := data.Data{
		TimestampMS: 1,
		Values: data.Values{
			"a": 10,
		},
	}

	sinkM.On("Process", d.ToImmutable()).Return(nil).Once()

	res, err := p.Process(ctx, d.ToImmutable())
	r.NoError(err)
	r.Len(res, 0)

	sinkM.On("Process", d.ToImmutable()).Return(errors.New("some error")).Once()
	res, err = p.Process(ctx, d.ToImmutable())
	r.NoError(err)
	r.Len(res, 0)
}
