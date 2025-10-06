package config

import (
	"time"

	"github.com/pkg/errors"
	"github.com/samber/lo"
	"golang.org/x/exp/slices"

	dbsink "urus.city/projects/hardware/engine/ext/persistence/sink/db"
	"urus.city/projects/hardware/engine/ext/persistence/sink/queuebuf"
	"urus.city/projects/hardware/engine/processor"
	"urus.city/projects/hardware/engine/schema"
	"urus.city/projects/hardware/kv/queue"
	"urus.city/projects/hardware/pull/api/serializers"
	"urus.city/projects/hardware/pull/tsdbregistry"
)

func (p *Parser) pipelineTopology(name string, prov processor.Provider, ec *ErrorContext) processor.Provider {
	return processor.AddNameAndErrorContext(
		processor.NewPipelineProvider(
			prov,
			processor.NewShuffleProvider(
				processor.
					ShuffleTake("*").
					RenameTo(schema.ChanPath(name, "*")),
			),
		),
		name,
		ec,
	)
}

func (p *Parser) sinkTopology(
	name string,
	exportedChannel []ExportedChannelConfig,
	pushP *pushParams,
	pullP *pullParams,
	ec *ErrorContext,
) (processor.Provider, error) {
	exports := lo.Map(
		exportedChannel,
		func(eCfg ExportedChannelConfig, _ int) processor.ShuffleRule {
			return processor.ShuffleRule{
				Channel: eCfg.Channel,
				As:      eCfg.RenameTo,
			}
		},
	)

	allSinksProcs := []processor.Provider{}

	// push is enabled
	if pushP != nil {
		var pushSinkProc processor.Provider
		if pushP.QueueConfig.Enabled {
			_, qSink, err := queuebuf.New[*queue.Queue[queuebuf.Data]](
				pushP.InnerSink,
				pushP.QueueConfig.DataTTL,
				queuebuf.QueueProviderFn[*queue.Queue[queuebuf.Data]](func(qh queue.Handler[queuebuf.Data]) (*queue.Queue[queuebuf.Data], error) {
					return p.qRegistry.AddQueue(name, qh)
				}),
			)
			if err != nil {
				return nil, errors.Wrapf(err, "new queue buffer")
			}

			pushSinkProc = processor.AddName(
				processor.NewSinkProvider(qSink),
				"queued-pusher",
			)
		} else {
			pushSinkProc = processor.AddName(
				processor.NewSinkProvider(pushP.InnerSink),
				"pusher",
			)
		}

		allSinksProcs = append(allSinksProcs, pushSinkProc)
	}

	// pull is enabled
	if pullP != nil {
		db, err := p.tsdbRegistry.ExposeDatabase(tsdbregistry.ExposedTSDBParams[float64]{
			Name:         name,
			TSSerializer: &serializers.DefaultSerializer{},
		})
		if err != nil {
			return nil, errors.Wrapf(err, "expose database")
		}

		allSinksProcs = append(
			allSinksProcs,
			processor.AddName(
				processor.NewSinkProvider(dbsink.New(db, pullP.DataTTL)),
				"dbwriter",
			),
		)
	}

	return processor.AddNameAndErrorContext(
		processor.NewPipelineProvider(
			processor.NewShuffleProvider(exports...),
			processor.NewFanoutProvider(allSinksProcs...),
		),
		name,
		ec,
	), nil
}

func (p *Parser) triggerTopology(name string, trigger processor.Provider, ec *ErrorContext) processor.Provider {
	return processor.AddNameAndErrorContext(trigger, name, ec)
}

func (p *Parser) finalTopology(
	pipelines []processor.Provider,
	triggers []processor.Provider,
	sinks []processor.Provider,
	locationInjector processor.Provider,
) (processor.Provider, error) {
	providers := []processor.Provider{
		processor.AddName(
			processor.NewFanoutProvider(append(
				slices.Clone(pipelines),
				processor.NewShuffleProvider(processor.ShuffleTake("*")),
			)...),
			"pipelines",
		),
	}

	if locationInjector != nil {
		providers = append(providers,
			processor.AddName(
				locationInjector, "location_injector",
			),
		)
	}

	providers = append(providers,
		processor.AddName(
			processor.NewFanoutProvider(append(
				slices.Clone(sinks),
				triggers...,
			)...),
			"sinks",
		),
	)

	procTree := processor.NewPipelineProvider(providers...)

	return procTree, nil
}

type pushParams struct {
	InnerSink   processor.Sink
	QueueConfig QueueConfig
}

type pullParams struct {
	DataTTL time.Duration
}
