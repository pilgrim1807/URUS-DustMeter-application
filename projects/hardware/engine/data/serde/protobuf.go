package serde

import (
	"google.golang.org/protobuf/proto"

	"urus.city/projects/hardware/common/go/serde"
	tsms "urus.city/projects/hardware/common/go/types/timestamp_ms"
	"urus.city/projects/hardware/engine/data"
	dproto "urus.city/projects/hardware/engine/data/serde/proto"
	"urus.city/projects/hardware/engine/schema"
)

// ImmutableDataProtobuf is a protobuf SerDe for `*data.ImmutableData`.
type ImmutableDataProtobuf struct{}

var _ serde.SerDe[*data.ImmutableData] = (*ImmutableDataProtobuf)(nil)

// Serialize ...
func (*ImmutableDataProtobuf) Serialize(d *data.ImmutableData) ([]byte, error) {
	pb := &dproto.Data{
		TimestampMs: d.TimestampMS().Int64(),
		Values:      make(map[string]float64, d.Values().Len()),
	}

	d.Values().Iterate(func(ch schema.Channel, val float64) bool {
		pb.Values[ch] = val
		return true
	})

	return proto.Marshal(pb)
}

// Deserialize ...
func (*ImmutableDataProtobuf) Deserialize(bs []byte) (*data.ImmutableData, error) {
	pb := &dproto.Data{}

	err := proto.Unmarshal(bs, pb)
	if err != nil {
		return nil, err
	}

	return data.NewImmutableData(
		tsms.TimestampMS(pb.TimestampMs),
		data.BuildImmutableValues(func(b *data.ImmutableValuesBuilder) {
			for ch, val := range pb.Values {
				b.Set(ch, val)
			}
		}),
	), nil
}
