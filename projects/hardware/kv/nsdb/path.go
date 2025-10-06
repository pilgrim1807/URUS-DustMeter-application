package nsdb

import (
	"golang.org/x/exp/slices"

	"urus.city/projects/hardware/kv"
)

type path []kv.Key

func (p path) Append(k kv.Key) path {
	return append(slices.Clone(p), k)
}
