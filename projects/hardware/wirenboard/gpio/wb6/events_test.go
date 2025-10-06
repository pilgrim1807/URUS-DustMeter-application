//go:build linux

package wb6

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/warthog618/gpiod"

	"urus.city/projects/hardware/wirenboard/gpio"
)

func TestWait(t *testing.T) {
	r := require.New(t)

	gpioM := gpio.NewProviderMock()
	defer gpioM.AssertExpectations(t)

	lineM := gpio.NewLineMock()
	defer lineM.AssertExpectations(t)

	ch := make(chan int)
	handler := func(evt gpiod.LineEvent) {
		ch <- 1
	}

	gpioM.On("RequestLine", "gpiochip4", 10, mock.Anything).
		Run(func(args mock.Arguments) {
			go func() {
				time.Sleep(200 * time.Millisecond)
				handler(gpiod.LineEvent{})
			}()
		}).
		Return(lineM, nil).Once()

	lineM.On("Close").Return(nil).Once()

	event, err := newWithHandler(gpioM, 138, ch, handler)
	r.NoError(err)

	val, err := event.Wait(context.Background())
	r.NoError(err)
	r.Equal(val, 1)
}

func TestHandler(t *testing.T) {
	var wg sync.WaitGroup

	r := require.New(t)

	ctx := context.Background()
	ch := make(chan int)

	h := newHandler(ctx, ch)

	wg.Add(1)
	go func() {
		wg.Done()
		h(gpiod.LineEvent{Type: gpiod.LineEventFallingEdge})
	}()
	res := <-ch
	r.Equal(0, res)

	wg.Add(1)
	go func() {
		wg.Done()
		h(gpiod.LineEvent{Type: gpiod.LineEventRisingEdge})
	}()

	res = <-ch
	r.Equal(1, res)
}
