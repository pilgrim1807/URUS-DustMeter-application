// Package source focuses on the sources part of the engine. It provides some interfaces
// and a couple of adapters which are used to conveniently organize third party
// source implementations.
package source

import (
	"context"

	"urus.city/projects/hardware/common/go/sync/supervisor"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/schema"
)

// Source is an active source. Active means it doesn't need to be polled.
// As soon as it has new data, it sends it to its output channel.
type Source interface {
	Out() <-chan data.Values
	OutputChannels() []schema.Channel
}

// RunnableSource is a source that can be controlled as a supervisor.Runnable
// (with it's Run() method).
type RunnableSource interface {
	Source
	supervisor.Runnable
}

// PollableSource is a passive source. Passive means it needs to be polled.
// In this case it's polled by Poller.
type PollableSource interface {
	Poll(context.Context) (data.Values, error)
	OutputChannels() []schema.Channel
}
