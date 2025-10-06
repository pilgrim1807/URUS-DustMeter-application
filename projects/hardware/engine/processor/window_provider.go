package processor

import (
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/pkg/errors"
	"github.com/samber/lo"

	"urus.city/projects/hardware/common/go/types/hashable"
	th "urus.city/projects/hardware/common/go/types/time_helpers"
	"urus.city/projects/hardware/engine/schema"
)

type windowProvider struct {
	window       th.Window
	aggrProvider AggregateProvider
	genGroup     func() string
}

var _ Provider = (*windowProvider)(nil)

// NewWindowProvider makes a Window processor provider.
//
// The provided processor's function is arggregating data by time windows.
// It calls AggregateProvider's NewAggregate() to create stateful aggregate
// when a new window is open, and then incrementally updates it until the window
// is closed. The current window is closed (and values emitted) only when
// a timestamp belonging to a future window is encountered in the data.
// The timestamps are taken from the data, meaning there's no time.Now() and stuff.
// Resulting windows are "tumbling" (have fixed size, don't overlap, no gaps in-between).
// Their alignment time grid can be controlled by setting wnd's offset.
func NewWindowProvider(wnd th.Window, aggrProvider AggregateProvider) Provider {
	return newProviderWithGroupGen(wnd, aggrProvider, uuid.NewString)
}

func newProviderWithGroupGen(
	wnd th.Window,
	aggrProvider AggregateProvider,
	genGroup func() string,
) Provider {
	return &windowProvider{
		window:       wnd,
		aggrProvider: aggrProvider,
		genGroup:     genGroup,
	}
}

func (pprov *windowProvider) NewProcessor(ktx Context) (Processor, []schema.ChannelWithSyncGroups, error) {
	ktx = ktx.AddHashPathStep(pprov.HashableParams())

	ktx.Logger().Infof("new proc %v%v", strings.Repeat("-", ktx.Depth()), pprov.Name())

	outSchema, err := pprov.checkSchema(ktx.CurrentSchema())
	if err != nil {
		return nil, nil, ktx.ContextualizeError(err)
	}

	proc, err := newWindowProcessor(
		ktx,
		pprov.window,
		pprov.aggrProvider,
	)
	if err != nil {
		return nil, nil, ktx.ContextualizeError(err)
	}

	return proc, outSchema, nil
}

func (pprov *windowProvider) HashableParams() hashable.Hashable {
	return hashable.Tagged("Window", hashable.Map{
		"window_size":   hashable.Number(pprov.window.Size),
		"window_offset": hashable.Number(pprov.window.Offset),
		"aggregate":     pprov.aggrProvider.HashableParams(),
	})
}

func (pprov *windowProvider) Name() string {
	return fmt.Sprintf("window(%s)", pprov.aggrProvider.Name())
}

func (pprov *windowProvider) checkSchema(inputSchema []schema.ChannelWithSyncGroups) (outputSchema []schema.ChannelWithSyncGroups, err error) {
	matchingChans, err := pprov.aggrProvider.CheckSchema(inputSchema)
	if err != nil {
		return nil, errors.Wrapf(err, "aggregate failed to check schema")
	}

	grp := pprov.genGroup()

	return lo.Map(matchingChans, func(chg schema.ChannelWithSyncGroups, _ int) schema.ChannelWithSyncGroups {
		return schema.ChannelWithSyncGroups{
			Channel: chg.Channel,
			Groups:  []schema.SyncGroup{grp},
		}
	}), nil
}
