package queue

import (
	"encoding/binary"
	"fmt"
	"time"

	"github.com/pkg/errors"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"urus.city/projects/hardware/kv"
	qproto "urus.city/projects/hardware/kv/queue/proto"
)

func (q *Queue[T]) createMessage(msg Message[T]) error {
	err := q.nsdb.Namespace(messagesNS).Update(func(tx kv.RWTransaction) error {
		ID, err := q.seq.Next(tx)
		if err != nil {
			return errors.Wrapf(err, "get next seq ID")
		}

		msg.ID = ID

		kve, err := q.serializeMessage(msg)
		if err != nil {
			return errors.Wrapf(err, "serialize message")
		}

		err = tx.Set(kve)
		if err != nil {
			return errors.Wrapf(err, "kv set")
		}

		return nil
	})
	if err != nil {
		return errors.Wrapf(err, "update tx")
	}

	return nil
}

func (q *Queue[T]) deleteMessage(ID MessageID) error {
	err := q.nsdb.Namespace(messagesNS).Update(func(tx kv.RWTransaction) error {
		err := tx.Delete(marshalID(ID))
		if err != nil {
			return errors.Wrapf(err, "kv delete")
		}

		return nil
	})
	if err != nil {
		return errors.Wrapf(err, "update tx")
	}

	return nil
}

func (q *Queue[T]) getFirstMessage() (Message[T], bool, error) {
	found := false
	firstMsg := Message[T]{}

	err := q.scanMessages(true, func(msg Message[T]) (bool, error) {
		found = true
		firstMsg = msg

		return false, nil
	})

	return firstMsg, found, errors.Wrapf(err, "scan messages")
}

func (q *Queue[T]) scanMessages(deSerPayload bool, iter func(msg Message[T]) (bool, error)) error {
	err := q.nsdb.Namespace(messagesNS).
		View(func(tx kv.ReadTransaction) error {
			return tx.ScanFromPrefix(nil, kv.ScanIteratorFunc(func(e *kv.Entry) (bool, error) {
				msg, err := q.deserializeMessage(e, deSerPayload)
				if err != nil {
					return false, errors.Wrapf(err, "deserialize message")
				}

				return iter(msg)
			}))
		})
	if err != nil {
		return errors.Wrapf(err, "view tx")
	}

	return nil
}

func (q *Queue[T]) serializeMessage(msg Message[T]) (*kv.Entry, error) {
	payloadBytes, err := q.serde.Serialize(msg.Payload)
	if err != nil {
		return nil, errors.Wrapf(err, "serialize payload")
	}

	pb := &qproto.Message{
		CreatedAt: timestamppb.New(msg.CreatedAt),
		Payload:   payloadBytes,
	}

	key := marshalID(msg.ID)

	val, err := proto.Marshal(pb)
	if err != nil {
		return nil, errors.Wrapf(err, "proto marshal")
	}

	kve := &kv.Entry{
		Key:       key,
		Value:     val,
		ExpiresAt: kv.UnixTSFromTime(msg.ExpiresAt),
	}

	return kve, nil
}

func (q *Queue[T]) deserializeMessage(kve *kv.Entry, deSerPayload bool) (Message[T], error) {
	ID, err := unmarshalID(kve.Key)
	if err != nil {
		return Message[T]{}, errors.Wrapf(err, "unmarshal id")
	}

	pb := &qproto.Message{}

	err = proto.Unmarshal(kve.Value, pb)
	if err != nil {
		return Message[T]{}, errors.Wrap(err, "unmarshal proto")
	}

	var payload T

	if deSerPayload {
		payload, err = q.serde.Deserialize(pb.Payload)
		if err != nil {
			return Message[T]{}, errors.Wrap(err, "deserialize payload")
		}
	}

	return Message[T]{
		ID:        ID,
		CreatedAt: pb.CreatedAt.AsTime().UTC(),
		ExpiresAt: time.Unix(int64(kve.ExpiresAt), 0).UTC(),
		Payload:   payload,
	}, nil
}

func marshalID(ID MessageID) []byte {
	res := make([]byte, 8)
	binary.BigEndian.PutUint64(res, uint64(ID))
	return res
}

func unmarshalID(bs []byte) (MessageID, error) {
	if len(bs) != 8 {
		return 0, fmt.Errorf("invalid timestamp bytes size (%v != 8)", len(bs))
	}
	return binary.BigEndian.Uint64(bs), nil
}
