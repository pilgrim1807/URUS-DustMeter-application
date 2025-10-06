package kafka_service_runner

import (
	"fmt"
	"math/rand"
	"testing"
	"time"

	"github.com/Shopify/sarama"
	"github.com/stretchr/testify/require"
)

func TestBatchMessagesByMaxMessages(t *testing.T) {
	doBatchMessagesTestCase(t, batchMessagesTestCase{
		maxDuration: 10 * time.Minute,
		maxMessages: 2,
		in: []*sarama.ConsumerMessage{
			{
				Value: []byte("m1"),
			},
			{
				Value: []byte("m2"),
			},
			{
				Value: []byte("m3"),
			},
			{
				Value: []byte("m4"),
			},
			{
				Value: []byte("m5"),
			},
		},
		expBatches: [][][]byte{
			{[]byte("m1"), []byte("m2")},
			{[]byte("m3"), []byte("m4")},
			{[]byte("m5")},
		},
	})
}

func TestBatchMessagesByFlushInterval(t *testing.T) {
	// timeline    | 0   30ms    60ms    90ms 110ms   120ms    150ms
	// message in  |     m1      m2      m3   |       m4       m5
	// batch intvl |                          *
	///

	doBatchMessagesTestCase(t, batchMessagesTestCase{
		inEachMessageDelay: 30 * time.Millisecond,
		maxDuration:        110 * time.Millisecond,
		maxMessages:        1000,
		in: []*sarama.ConsumerMessage{
			{
				Value: []byte("m1"),
			},
			{
				Value: []byte("m2"),
			},
			{
				Value: []byte("m3"),
			},
			{
				Value: []byte("m4"),
			},
			{
				Value: []byte("m5"),
			},
		},
		expBatches: [][][]byte{
			{[]byte("m1"), []byte("m2"), []byte("m3")},
			{[]byte("m4"), []byte("m5")},
		},
	})
}

func TestBatchMessagesFuzzEnsureDelivery(t *testing.T) {
	r := require.New(t)

	numMsgs := 10
	numTests := 20

	in := []*sarama.ConsumerMessage{}
	for i := 0; i < numMsgs; i++ {
		in = append(in, &sarama.ConsumerMessage{
			Value: []byte(fmt.Sprintf("m-%d", i)),
		})
	}

	for i := 0; i < numTests; i++ {
		maxDuration := time.Duration(10+rand.Intn(90)) * time.Millisecond
		maxMessages := 1 + rand.Intn(numMsgs*2)
		msgDelay := time.Duration(rand.Intn(100)) * time.Millisecond

		fmt.Printf("[run %d of %d] processing fuzzy case | BatchInterval=%v BatchMaxMessages=%v msgDelay=%v\n", i+1, numTests, maxDuration, maxMessages, msgDelay)

		recvdMsgs := flattenBatches(receiveAllInBatches(feedMessagesToChan(in, msgDelay), maxDuration, maxMessages))

		r.Len(recvdMsgs, numMsgs)

		for j := 0; j < numMsgs; j++ {
			r.Equal(in[j].Value, recvdMsgs[j].Value)
		}
	}
}

type batchMessagesTestCase struct {
	in                 []*sarama.ConsumerMessage
	inEachMessageDelay time.Duration
	maxDuration        time.Duration
	maxMessages        int
	expBatches         [][][]byte
}

func doBatchMessagesTestCase(t *testing.T, tc batchMessagesTestCase) {
	r := require.New(t)

	recvdBatches := receiveAllInBatches(feedMessagesToChan(tc.in, tc.inEachMessageDelay), tc.maxDuration, tc.maxMessages)

	r.Len(recvdBatches, len(tc.expBatches))

	for i := range recvdBatches {
		r.Equal(len(tc.expBatches[i]), len(recvdBatches[i]))

		for j := range recvdBatches[i] {
			r.Equal(tc.expBatches[i][j], recvdBatches[i][j].Value)
		}
	}
}

func feedMessagesToChan(msgs []*sarama.ConsumerMessage, delay time.Duration) <-chan *sarama.ConsumerMessage {
	msgsc := make(chan *sarama.ConsumerMessage, len(msgs))
	go func() {
		for _, m := range msgs {
			time.Sleep(delay)
			msgsc <- m
		}
		close(msgsc)
	}()
	return msgsc
}

func receiveAllInBatches(msgsc <-chan *sarama.ConsumerMessage, maxDuration time.Duration, maxMessages int) [][]*sarama.ConsumerMessage {
	res := [][]*sarama.ConsumerMessage{}
	batchHandlerFn := func(bmsgs []*sarama.ConsumerMessage) error {
		res = append(res, bmsgs)
		return nil
	}
	err := BatchMessages(msgsc, batchHandlerFn, maxDuration, maxMessages)
	if err != nil {
		panic("never happens")
	}
	return res
}

func flattenBatches(batches [][]*sarama.ConsumerMessage) []*sarama.ConsumerMessage {
	res := []*sarama.ConsumerMessage{}

	for _, b := range batches {
		res = append(res, b...)
	}

	return res
}
