package testutils

import (
	"fmt"
	"log"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// Switch is a test switcher which records all on's and off's.
type Switch struct {
	t        *testing.T
	start    time.Time
	turnOns  []time.Duration
	turnOffs []time.Duration
}

// NewSwitch ...
func NewSwitch(t *testing.T) *Switch {
	return &Switch{
		start: time.Now(),
		t:     t,
	}
}

// Switch ...
func (s *Switch) Switch(on bool) error {
	now := time.Now()

	dt := now.Sub(s.start)

	log.Printf("SWITCH: %v (%v)", on, dt.Milliseconds())

	if on {
		s.turnOns = append(s.turnOns, dt)
	} else {
		s.turnOffs = append(s.turnOffs, dt)
	}

	return nil
}

// Spans returns all "on-off" spans it has seen.
func (s *Switch) Spans() []OnOffSpan {
	require.Equalf(s.t, len(s.turnOns), len(s.turnOffs), "num of turn on's not equal num of turn off's")
	return spansFromOnOffs(s.turnOns, s.turnOffs)
}

// OnOffSpan is a time span starting when the switch was turned on and ending
// when it was off.
type OnOffSpan struct {
	StartMS, EndMS int
}

// String ...
func (s OnOffSpan) String() string {
	return fmt.Sprintf("{start=%v end=%v}", s.StartMS, s.EndMS)
}

// RequireEqualSpans compares two lists of "on-off" spans for "equality"
// (actually there's a 25ms delta used in the comparison).
func RequireEqualSpans(t *testing.T, exp, act []OnOffSpan) {
	t.Helper()
	r := require.New(t)

	r.Equal(len(exp), len(act), "span count differs;\nexp: %v;\ngot: %v", exp, act)

	delta := 25 * time.Millisecond

	for i := range exp {
		r.InDeltaf(
			float64(exp[i].StartMS),
			float64(act[i].StartMS),
			ms(delta),
			"span start differs; exp: %v; got: %v;\nexp slices: %v;\ngot slices: %v", exp[i], act[i], exp, act,
		)
		r.InDeltaf(
			float64(exp[i].EndMS),
			float64(act[i].EndMS),
			ms(delta),
			"span end differs; exp: %v; got: %v;\nexp slices: %v;\ngot slices: %v", exp[i], act[i], exp, act,
		)
	}
}

func ms(dt time.Duration) float64 {
	return float64(dt.Milliseconds())
}

func spansFromOnOffs(ons, offs []time.Duration) []OnOffSpan {
	res := []OnOffSpan{}
	for i := range ons {
		res = append(res, OnOffSpan{
			int(ons[i].Milliseconds()),
			int(offs[i].Milliseconds()),
		})
	}
	return res
}
