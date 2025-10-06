package bbolt

import (
	"encoding/binary"
	"fmt"

	"github.com/pkg/errors"
	"golang.org/x/exp/slices"

	"urus.city/projects/hardware/kv"
)

type metaFlag byte

const (
	metaFlagNoMeta metaFlag = 0
	metaFlagTTL    metaFlag = 1
)

type dataItem struct {
	expiresAt uint64
	value     kv.Value
}

type ttlKey struct {
	expiresAt uint64
	dataKey   kv.Value
}

func marshalDataItem(item dataItem) []byte {
	// size: meta flag + ttl timestamp + value
	bs := make([]byte, 0, 1+8+len(item.value))

	if item.expiresAt > 0 {
		bs = append(bs, byte(metaFlagTTL))
		bs = append(bs, marshalTS(item.expiresAt)...)
	} else {
		bs = append(bs, byte(metaFlagNoMeta))
	}

	return append(bs, item.value...)
}

func unmarshalDataItem(v kv.Value) (dataItem, error) {
	if len(v) == 0 {
		return dataItem{}, fmt.Errorf("invalid value length 0")
	}

	var expiresAt uint64
	var data []byte
	if v[0] == byte(metaFlagTTL) {
		if len(v) < 9 {
			return dataItem{}, fmt.Errorf("invalid value length (%v < 9)", len(v))
		}

		var err error
		expiresAt, err = unmarshalTS(v[1:9])
		if err != nil {
			return dataItem{}, err
		}

		data = slices.Clone(v[9:])
	} else {
		data = slices.Clone(v[1:])
	}

	return dataItem{
		value:     data,
		expiresAt: expiresAt,
	}, nil
}

func unmarshalTTLKey(k []byte) (ttlKey, error) {
	if len(k) < 9 {
		return ttlKey{}, fmt.Errorf("invalid TTL key size (%v < 9)", len(k))
	}

	expiresAt, err := unmarshalTS(k[:8])
	if err != nil {
		return ttlKey{}, errors.Wrapf(err, "unmarshal TTL key")
	}

	return ttlKey{
		expiresAt: expiresAt,
		dataKey:   slices.Clone(k[8:]),
	}, nil
}

func marshalTTLKey(tk ttlKey) []byte {
	return append(marshalTS(tk.expiresAt), tk.dataKey...)
}

func marshalTS(ts uint64) []byte {
	res := [8]byte{}
	binary.BigEndian.PutUint64(res[:], ts)
	return res[:]
}

func unmarshalTS(bs []byte) (uint64, error) {
	if len(bs) != 8 {
		return 0, fmt.Errorf("invalid timestamp bytes size (%v != 8)", len(bs))
	}

	return binary.BigEndian.Uint64(bs), nil
}

func (it *dataItem) toTTLKey(k kv.Key) kv.Key {
	return append(marshalTS(it.expiresAt), k...)
}

func (it *dataItem) isExpired(nowTS uint64) bool {
	return it.expiresAt > 0 && it.expiresAt <= nowTS
}

func (it *dataItem) hasTTL() bool {
	return it.expiresAt > 0
}

func mapError(err error) error {
	return err
}
