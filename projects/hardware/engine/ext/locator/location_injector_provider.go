package locator

import (
	"strings"

	"github.com/pkg/errors"
	"golang.org/x/exp/slices"

	"urus.city/projects/hardware/common/go/types/hashable"
	"urus.city/projects/hardware/engine/processor"
	"urus.city/projects/hardware/engine/schema"
)

type locationInjectorProvider struct {
	cfg LocationInjectorConfig
}

var _ processor.Provider = (*locationInjectorProvider)(nil)

// NewLocationInjectorProvider creates new location injector provider whose processor
// adds channels with GPS location.
func NewLocationInjectorProvider(cfg LocationInjectorConfig) (processor.Provider, error) {
	if err := cfg.Validate(); err != nil {
		return nil, errors.Wrap(err, "invalid config")
	}

	return &locationInjectorProvider{
		cfg: cfg,
	}, nil
}

// NewProcessor creates new location injector processor
func (pprov *locationInjectorProvider) NewProcessor(ktx processor.Context) (processor.Processor, []schema.ChannelWithSyncGroups, error) {
	ktx.Logger().Infof("new proc %v%v", strings.Repeat("-", ktx.Depth()), pprov.Name())

	inSchema := ktx.CurrentSchema()
	groups := schema.UniqueGroups(inSchema)

	outSchema := append(
		slices.Clone(inSchema),
		schema.ChannelWithSyncGroups{
			Channel: pprov.cfg.LatChannel,
			Groups:  groups,
		},
		schema.ChannelWithSyncGroups{
			Channel: pprov.cfg.LonChannel,
			Groups:  groups,
		},
	)

	proc := newLocationInjectorProcessor(pprov.cfg)

	return proc, outSchema, nil
}

func (pprov *locationInjectorProvider) HashableParams() hashable.Hashable {
	return hashable.UnorderedList(
		hashable.String(pprov.cfg.LatChannel),
		hashable.String(pprov.cfg.LonChannel),
	)
}

func (pprov *locationInjectorProvider) Name() string {
	return "location_injector"
}
