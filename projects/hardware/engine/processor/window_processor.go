package processor

import (
	"context"
	"fmt"
	"time"

	"github.com/pkg/errors"
	"google.golang.org/protobuf/proto"

	th "urus.city/projects/hardware/common/go/types/time_helpers"
	tsms "urus.city/projects/hardware/common/go/types/timestamp_ms"
	"urus.city/projects/hardware/engine/data"
	pproto "urus.city/projects/hardware/engine/processor/proto"
)

const defaultWindowStateTTL = 24 * 7 * time.Hour // one week

type windowProcessor struct {
	ktx Context

	window       th.Window
	aggrProvider AggregateProvider

	state *windowState
}

var _ Processor = (*windowProcessor)(nil)

type windowState struct {
	startMS   tsms.TimestampMS
	aggrState Aggregate
}

func newWindowProcessor(
	ktx Context,
	wnd th.Window,
	aggrProvider AggregateProvider,
) (Processor, error) {
	if wnd.Size <= 0 {
		return nil, fmt.Errorf("window size must be greater than zero")
	}

	if aggrProvider == nil {
		return nil, fmt.Errorf("aggregate provider must not be nil")
	}

	return &windowProcessor{
		ktx:          ktx,
		window:       wnd,
		aggrProvider: aggrProvider,
	}, nil
}

func (p *windowProcessor) Process(ctx context.Context, d *data.ImmutableData) ([]*data.ImmutableData, error) {
	dataWindowStartMS := d.TimestampMS().TruncByWindow(p.window)
	// TODO: [later] it's not necessary to copy it here, but it would require
	// rewriting aggregate API, implementation, test cases, etc.
	// It wouldn't gain significant performance, so leave it as it is right now.
	vals := d.Values().ToMutable()

	err := p.initState(ctx, dataWindowStartMS)
	if err != nil {
		return nil, contextualizeErrorf(p.ktx, err, "failed to init window state")
	}

	// data is from the past, so we don't care
	if dataWindowStartMS < p.state.startMS {
		p.ktx.Logger().Infof("late arrival detected; current window start=%v; data ts=%v", p.state.startMS, d.TimestampMS)
		return []*data.ImmutableData{}, nil
	}

	// data belongs to the current window
	// update the current window's state and save it
	if dataWindowStartMS == p.state.startMS {
		p.state.aggrState.Update(vals)
		err := p.saveState(ctx)
		if err != nil {
			return nil, contextualizeErrorf(p.ktx, err, "failed to save state")
		}
		return []*data.ImmutableData{}, nil
	}

	// data belongs to a window which is in the future relative to the current window
	// remember the current window's aggregate current values and start timestamp to pass it downstream
	// reinit the current window's state,
	//   update it with the data and save it

	startMS := p.state.startMS
	res := p.state.aggrState.CurrentValues()

	p.state = &windowState{
		startMS:   dataWindowStartMS,
		aggrState: p.aggrProvider.NewAggregate(),
	}

	p.state.aggrState.Update(vals)
	err = p.saveState(ctx)
	if err != nil {
		return []*data.ImmutableData{}, contextualizeErrorf(p.ktx, err, "failed to save state")
	}

	// don't return anything if there're no values
	if len(res) == 0 {
		return []*data.ImmutableData{}, nil
	}

	return []*data.ImmutableData{
		data.NewImmutableData(startMS, res.ToImmutable()),
	}, nil
}

func (p *windowProcessor) initState(ctx context.Context, dataWindowStartMS tsms.TimestampMS) error {
	if p.state != nil {
		// already inited
		return nil
	}

	p.ktx.Logger().Infof("initializing window state")

	// attemp loading previous state if it exists
	prevState, found, err := p.loadSavedState(ctx)
	if err != nil {
		return errors.Wrapf(err, "failed to load previous state")
	}

	// if the saved state has been loaded ok, set it as the current state
	if found {
		p.state = prevState

		p.ktx.Logger().Infof("loaded previous state: start_ms: %+v; aggrState: %+v", p.state.startMS, p.state.aggrState)

		return nil
	}

	// otherwise init a new state
	p.state = &windowState{
		startMS:   dataWindowStartMS,
		aggrState: p.aggrProvider.NewAggregate(),
	}

	return nil
}

func (p *windowProcessor) loadSavedState(ctx context.Context) (*windowState, bool, error) {
	key := p.stateKey()
	p.ktx.Logger().Infof("loading previous state (key=%v)", key)

	bytes, found, err := p.ktx.Store().Get(key)
	if err != nil {
		return nil, false, errors.Wrapf(err, "failed to load previous window state from a store")
	}

	if !found {
		p.ktx.Logger().Infof("no previous state found")
		return nil, false, nil
	}

	savedState := &windowState{}

	err = savedState.Unmarshal(bytes, p.aggrProvider)
	if err != nil {
		p.ktx.Logger().Errorf("failed to unmarshal previous window state; it can be corrupted, ignoring: %v", err)
		return nil, false, nil
	}

	return savedState, true, nil
}

func (p *windowProcessor) saveState(ctx context.Context) error {
	key := p.stateKey()
	p.ktx.Logger().Infof("saving state (key=%v)", key)

	bs, err := p.state.Marshal()
	if err != nil {
		return errors.Wrapf(err, "failed to marshal window state")
	}

	err = p.ktx.Store().Put(key, bs, defaultWindowStateTTL)
	if err != nil {
		return errors.Wrapf(err, "failed to store window state")
	}

	return nil
}

func (p *windowProcessor) stateKey() string {
	return "window_state"
}

func (ws *windowState) Marshal() ([]byte, error) {
	aggrStateBS, err := ws.aggrState.MarshalState()
	if err != nil {
		return nil, errors.Wrapf(err, "failed to marhsal aggregate state")
	}

	dto := &pproto.WindowState{
		StartMs:        ws.startMS.Int64(),
		AggregateState: aggrStateBS,
	}

	bs, err := proto.Marshal(dto)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to marhsal window state")
	}

	return bs, nil
}

func (ws *windowState) Unmarshal(bytes []byte, ap AggregateProvider) error {
	dto := &pproto.WindowState{}
	err := proto.Unmarshal(bytes, dto)
	if err != nil {
		return errors.Wrapf(err, "failed to unmarshal previous window state from a store")
	}

	a := ap.NewAggregate()
	err = a.UnmarshalState(dto.AggregateState)
	if err != nil {
		return errors.Wrapf(err, "failed to unmarshal previous window aggregate state from a store")
	}

	*ws = windowState{
		startMS:   tsms.FromMilliseconds(dto.StartMs),
		aggrState: a,
	}

	return nil
}
