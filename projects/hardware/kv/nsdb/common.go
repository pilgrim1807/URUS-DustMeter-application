package nsdb

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"fmt"

	"github.com/pkg/errors"
	"github.com/samber/lo"
	"google.golang.org/protobuf/proto"

	g "urus.city/projects/hardware/common/go/generics"
	"urus.city/projects/hardware/kv"
	nsproto "urus.city/projects/hardware/kv/nsdb/proto"
)

var idSeqKey = []byte("namespace_id")

type recordKind byte

const (
	recordKindIndex recordKind = 'i'
	recordKindData  recordKind = 'd'

	pathDelim = ':'
)

func marshalID(ID uint64) []byte {
	res := make([]byte, 8)
	binary.BigEndian.PutUint64(res, ID)
	return res
}

func unmarshalID(bs []byte) (uint64, error) {
	if len(bs) != 8 {
		return 0, fmt.Errorf("uint64 ID should be represented with 8 bytes, got %d", len(bs))
	}
	return binary.BigEndian.Uint64(bs), nil
}

func prefixDataKey(meta *nsproto.NamespaceMeta, k kv.Key) kv.Key {
	return concat([][]byte{
		singleB(recordKindData),
		marshalID(meta.Id),
		k,
	})
}

func unprefixDataKey(k kv.Key) (kv.Key, error) {
	// strip data prefix ('d', 1 byte) + namespace ID (uint64, 8 bytes)
	toStrip := 1 + 8

	if len(k) < toStrip {
		return nil, fmt.Errorf("BUG: raw key is shorter than the minimal prefix (ns ID): %v", len(k))
	}
	return k[toStrip:], nil
}

func prefixIndexKey(pathBytes kv.Key) kv.Key {
	return concat([][]byte{
		singleB(recordKindIndex),
		pathBytes,
	})
}

func marshalMeta(meta *nsproto.NamespaceMeta) ([]byte, error) {
	return proto.Marshal(meta)
}

func unmarshalMeta(bs []byte) (*nsproto.NamespaceMeta, error) {
	res := &nsproto.NamespaceMeta{}
	err := proto.Unmarshal(bs, res)
	return res, err
}

func marshalPath(p path) []byte {
	enc := base64.StdEncoding

	return bytes.Join(
		lo.Map(p, func(el []byte, _ int) []byte {
			buf := make([]byte, enc.EncodedLen(len(el)))
			enc.Encode(buf, el)
			return buf
		}),
		singleB(pathDelim),
	)
}

func unmarshalPath(bs []byte) (path, error) {
	enc := base64.StdEncoding

	return g.MapWithError(
		bytes.Split(bs, singleB(pathDelim)),
		func(step []byte, _ int) (kv.Key, error) {
			el := make([]byte, enc.DecodedLen(len(bs)))
			n, err := enc.Decode(el, step)
			if err != nil {
				return nil, errors.Wrapf(err, "base64 decode")
			}

			return el[:n], nil
		},
	)
}

func concat(bss [][]byte) []byte {
	return bytes.Join(bss, nil)
}

func single[T any](x T) []T {
	return []T{x}
}

func singleB[B ~byte | ~rune](x B) []byte {
	return single(byte(x))
}
