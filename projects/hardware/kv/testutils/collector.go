package testutils

import "urus.city/projects/hardware/kv"

type collector struct {
	stopOn kv.Key

	collected []keyVal
}

var _ kv.ScanIterator = (*collector)(nil)

// HandleNext implements `kv.ScanIterator`.
func (c *collector) HandleNext(e *kv.Entry) (bool, error) {
	c.collected = append(c.collected, keyVal{string(e.Key), string(e.Value)})

	return !kv.KeysEqual(c.stopOn, e.Key), nil
}

type keyVal struct {
	k string
	v string
}
