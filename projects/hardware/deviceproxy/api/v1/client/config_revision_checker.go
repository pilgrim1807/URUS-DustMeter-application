package client

import "sync"

type configRevisionChecker struct {
	lock               *sync.Mutex
	prevRev            string
	isPrevRevSet       bool
	isRevChangedBefore bool
	offendingRev       string
	handler            ServerConfigChangeHandler
}

func newConfigRevisionChecker(handler ServerConfigChangeHandler) *configRevisionChecker {
	return &configRevisionChecker{
		lock:    &sync.Mutex{},
		handler: handler,
	}
}

// CheckConfigRevision compares some config revision to the previously seen
// one (if any).
//
// If it's the first call, it just stores the revision for comparisons in
// subsequent calls.
//
// If it has already been called, and the new revision differs from the already
// seen one does the following:
//   - updates it's state, setting a flag that denotes that a change has been
//     detected
//   - invokes the handler to notify about the change
//   - returns an error
//
// If it has already been called and the change detection flag is already set,
// it just returns an error. It doesn't invoke the handler again. The handler
// is called only once during the lifecycle of this object!
func (c *configRevisionChecker) CheckConfigRevision(newRev string) error {
	c.lock.Lock()
	defer c.lock.Unlock()

	// First ever call.
	if !c.isPrevRevSet {
		c.isPrevRevSet = true
		c.prevRev = newRev
		return nil
	}

	// The rev has changed before the current call, just return an error.
	if c.isRevChangedBefore {
		return ServerConfigChangedError(ServerConfigChangeEvent{
			Old: c.prevRev,
			New: c.offendingRev,
		})
	}

	// The new revision differs from the prev revision.
	// Change the state and call the handler.
	if newRev != c.prevRev {
		c.isRevChangedBefore = true
		c.offendingRev = newRev
		evt := ServerConfigChangeEvent{
			Old: c.prevRev,
			New: c.offendingRev,
		}

		c.handler.OnServerConfigChange(evt)

		return ServerConfigChangedError(evt)
	}

	return nil
}
