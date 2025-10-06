package kafka_service_runner

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/Shopify/sarama"
	"github.com/stretchr/testify/require"

	ktu "urus.city/common/go/testing/kafka"
)

func defaultTestConfig(mutFns ...func(*Config)) Config {
	conf := Config{
		ConsumerGroupID:  "g1",
		KafkaAddrs:       []string{"abc"},
		ProcessingDelay:  0,
		TopicIn:          []string{"in"},
		AllowRetries:     true,
		TopicRetry:       "retry",
		AllowDLQ:         true,
		TopicDLQ:         "dlq",
		BatchInterval:    0 * time.Second,
		BatchMaxMessages: 1,
		SkipNilMessages:  true,
	}

	for _, fn := range mutFns {
		fn(&conf)
	}

	return conf
}

func TestAllSucceed(t *testing.T) {
	doTestCase(t, defaultTestConfig(), testCase{
		in: []*sarama.ConsumerMessage{
			// successful message
			{
				Key:    []byte("privet-k"),
				Value:  []byte("ok!-m1"),
				Offset: 1,
			},
		},
		expMarks: []int64{1},
	})
}

func TestRetryableMessageRouting(t *testing.T) {
	// retryable error
	doTestCase(t, defaultTestConfig(), testCase{
		in: []*sarama.ConsumerMessage{
			// message causing a retryable error
			{
				Key:    []byte("m2-k"),
				Value:  []byte("r!-m2"),
				Offset: 3,
			},
		},
		expMarks: []int64{3},
		expInRetry: []simpleMsg{
			{
				Headers: []sarama.RecordHeader{
					{
						Key: []byte("ksr-retry-info"),
						Value: retryInfoToBytes(&RetryInfo{
							Attempts: 1,
							LastErrors: []ServiceError{
								{
									Message: "retry-err",
									Code:    1,
								},
							},
						}),
					},
				},
				Key:   []byte("m2-k"),
				Value: []byte("r!-m2"),
			},
		},
	})
}

func TestErrorOnMisconfiguredRetry(t *testing.T) {
	cfg := defaultTestConfig()
	cfg.AllowRetries = false

	doTestCase(t, cfg, testCase{
		in: []*sarama.ConsumerMessage{
			{
				Key:    []byte("m2-k"),
				Value:  []byte("r!-m2"),
				Offset: 3,
			},
		},
		expMarks: []int64{},
		expErr:   fmt.Errorf("misconfiguration: retry is used while AllowRetries is disabled"),
	})
}

func TestErrorOnMisconfiguredDLQ(t *testing.T) {
	cfg := defaultTestConfig()
	cfg.AllowDLQ = false

	doTestCase(t, cfg, testCase{
		in: []*sarama.ConsumerMessage{
			{
				Key:    []byte("m2-k"),
				Value:  []byte("d!-m2"),
				Offset: 3,
			},
		},
		expMarks: []int64{},
		expErr:   fmt.Errorf("misconfiguration: retry is used while AllowDLQ is disabled"),
	})
}

func TestNonRetryableMessageRouting(t *testing.T) {
	doTestCase(t, defaultTestConfig(), testCase{
		in: []*sarama.ConsumerMessage{
			// message causing a non-retryable (dlq) error
			{
				Key:    []byte("m2-k"),
				Value:  []byte("d!-m2"),
				Offset: 3,
			},
		},
		expMarks: []int64{3},
		expInDLQ: []simpleMsg{
			{
				Headers: []sarama.RecordHeader{
					{
						Key: []byte("ksr-retry-info"),
						Value: retryInfoToBytes(&RetryInfo{
							Attempts: 1,
							LastErrors: []ServiceError{
								{
									Message: "dlq-err",
									Code:    2,
								},
							},
						}),
					},
				},
				Key:   []byte("m2-k"),
				Value: []byte("d!-m2"),
			},
		},
	})
}

func TestFatalErrorMessageHandling(t *testing.T) {
	doTestCase(t, defaultTestConfig(), testCase{
		in: []*sarama.ConsumerMessage{
			// message causing a fatal error
			{
				Key:    []byte("m2-k"),
				Value:  []byte("f!-m2"),
				Offset: 3,
			},
		},
		expMarks:   []int64{},
		expInRetry: []simpleMsg{},
		expInDLQ:   []simpleMsg{},
		expErr:     fmt.Errorf("fatal-err"),
	})
}

func TestForgottenToAckMessages(t *testing.T) {
	doTestCase(t, defaultTestConfig(), testCase{
		in: []*sarama.ConsumerMessage{
			// successful message
			{
				Key:    []byte("privet-k"),
				Value:  []byte("ok!-m1"),
				Offset: 1,
			},
			// message which won't be acked by our test svc
			{
				Value:  []byte("no ack here"),
				Offset: 3,
			},
		},
		expMarks: []int64{1},
		expErr:   fmt.Errorf("service forgot to ack message #0 in bulk"),
	})
}

func TestNoAcksMode(t *testing.T) {
	doTestCase(
		t,
		defaultTestConfig(func(c *Config) { c.NoAcksMode = true }),
		testCase{
			in: []*sarama.ConsumerMessage{
				// successful message
				{
					Key:    []byte("privet-k"),
					Value:  []byte("ok!-m1"),
					Offset: 1,
				},
				// message which won't be acked by our test svc
				{
					Value:  []byte("no ack here"),
					Offset: 3,
				},
			},
			expMarks: []int64{},
			expErr:   nil,
		},
	)
}

func TestCombined(t *testing.T) {
	// 1 - success
	// 2 - retry
	// 3 - dlq
	// 4 - fatal
	// 5 - success
	doTestCase(t, defaultTestConfig(), testCase{
		in: []*sarama.ConsumerMessage{
			{
				Key:    []byte("m1-k"),
				Value:  []byte("ok!-m1"),
				Offset: 1,
			},
			{
				Key:    []byte("m2-k"),
				Value:  []byte("r!-m2"),
				Offset: 2,
			},
			{
				Key:    []byte("m3-k"),
				Value:  []byte("d!-m3"),
				Offset: 3,
			},
			{
				Key:    []byte("m4-k"),
				Value:  []byte("f!-m4"),
				Offset: 4,
			},
			{
				Key:    []byte("m5-k"),
				Value:  []byte("ok!-m5"),
				Offset: 5,
			},
		},
		expMarks: []int64{1, 2, 3},
		expInRetry: []simpleMsg{
			{
				Headers: []sarama.RecordHeader{
					{
						Key: []byte("ksr-retry-info"),
						Value: retryInfoToBytes(&RetryInfo{
							Attempts: 1,
							LastErrors: []ServiceError{
								{
									Message: "retry-err",
									Code:    1,
								},
							},
						}),
					},
				},
				Key:   []byte("m2-k"),
				Value: []byte("r!-m2"),
			},
		},
		expInDLQ: []simpleMsg{
			{
				Headers: []sarama.RecordHeader{
					{
						Key: []byte("ksr-retry-info"),
						Value: retryInfoToBytes(&RetryInfo{
							Attempts: 1,
							LastErrors: []ServiceError{
								{
									Message: "dlq-err",
									Code:    2,
								},
							},
						}),
					},
				},
				Key:   []byte("m3-k"),
				Value: []byte("d!-m3"),
			},
		},
		expErr: fmt.Errorf("fatal-err"),
	})
}

func TestDelayedMessageProcessing(t *testing.T) {
	r := require.New(t)

	cfg := defaultTestConfig()
	cfg.ProcessingDelay = 2 * time.Second

	in := []*sarama.ConsumerMessage{
		{
			Timestamp: time.Now(),
			Value:     []byte("m1"),
		},
		{
			Timestamp: time.Now().Add(2 * time.Second),
			Value:     []byte("m2"),
		},
	}

	type msgRecvInfo = struct {
		recvTime time.Time
		msg      BatchMessage
	}

	recvdMsgs := []msgRecvInfo{}
	svc := ServiceFn(func(ctx context.Context, msgs []BatchMessage) error {
		for _, msg := range msgs {
			msg.MarkSuccess()
			recvdMsgs = append(recvdMsgs, msgRecvInfo{
				recvTime: time.Now(),
				msg:      msg,
			})
		}

		return nil
	})

	ctx := context.Background()

	cg := ktu.NewTestConsumerGroup(ctx, in)
	tp := ktu.NewTestProducer()

	runner := new(cfg, nil, cg, tp)

	err := runner.Run(ctx, svc)
	r.ErrorIs(err, ktu.ErrAlreadyConsumed)
	runner.Stop()

	r.Equal(len(in), len(recvdMsgs))

	for i := range in {
		r.Equal(in[i].Value, recvdMsgs[i].msg.Message())

		recvTime := recvdMsgs[i].recvTime
		expRecvTime := in[i].Timestamp.Add(cfg.ProcessingDelay)
		r.True(recvTime.Equal(expRecvTime) || recvTime.After(expRecvTime))
	}
}

func TestEarlyArrivalsDontHangWithDelayOff(t *testing.T) {
	r := require.New(t)

	cfg := defaultTestConfig()
	cfg.ProcessingDelay = 0

	now := time.Now()

	in := []*sarama.ConsumerMessage{
		{
			Timestamp: now.Add(5 * time.Second),
			Value:     []byte("m2"),
		},
	}

	type msgRecvInfo = struct {
		recvTime time.Time
		msg      BatchMessage
	}

	recvdMsgs := []msgRecvInfo{}
	svc := ServiceFn(func(ctx context.Context, msgs []BatchMessage) error {
		for _, msg := range msgs {
			msg.MarkSuccess()
			recvdMsgs = append(recvdMsgs, msgRecvInfo{
				recvTime: time.Now(),
				msg:      msg,
			})
		}

		return nil
	})

	ctx := context.Background()

	cg := ktu.NewTestConsumerGroup(ctx, in)
	tp := ktu.NewTestProducer()

	runner := new(cfg, nil, cg, tp)

	err := runner.Run(ctx, svc)
	r.ErrorIs(err, ktu.ErrAlreadyConsumed)
	runner.Stop()

	r.Equal(len(in), len(recvdMsgs))

	for i := range in {
		r.Equal(in[i].Value, recvdMsgs[i].msg.Message())

		recvTime := recvdMsgs[i].recvTime
		r.True(recvTime.Before(now.Add(1 * time.Second)))
	}
}

func TestDelayedMessageProcessingCancel(t *testing.T) {
	r := require.New(t)

	cfg := defaultTestConfig()
	cfg.ProcessingDelay = 1 * time.Millisecond

	in := []*sarama.ConsumerMessage{
		{
			Timestamp: time.Now(),
			Value:     []byte("m1"),
		},
		// session cancel will happen before it's this message's turn to be processed
		{
			Timestamp: time.Now().Add(10 * time.Second),
			Value:     []byte("m2"),
		},
	}

	type msgRecvInfo = struct {
		recvTime time.Time
		msg      BatchMessage
	}

	recvdMsgs := []msgRecvInfo{}
	svc := ServiceFn(func(ctx context.Context, msgs []BatchMessage) error {
		for _, msg := range msgs {
			msg.MarkSuccess()
			recvdMsgs = append(recvdMsgs, msgRecvInfo{
				recvTime: time.Now(),
				msg:      msg,
			})
		}

		return nil
	})

	sessCtx, cancelSess := context.WithCancel(context.Background())

	ctx := context.Background()

	cg := ktu.NewTestConsumerGroup(sessCtx, in)
	tp := ktu.NewTestProducer()

	runner := new(cfg, nil, cg, tp)

	go func() {
		time.Sleep(2 * time.Second)
		cancelSess()
	}()

	err := runner.Run(ctx, svc)
	r.ErrorIs(err, ktu.ErrAlreadyConsumed)
	runner.Stop()

	r.Equal(1, len(recvdMsgs))

	r.Equal(in[0].Value, recvdMsgs[0].msg.Message())
}

func TestBatchingWorks(t *testing.T) {
	cfg := defaultTestConfig()
	cfg.BatchInterval = 10 * time.Minute
	cfg.BatchMaxMessages = 2

	doBatchTestCase(t, cfg, batchTestCase{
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

func TestSkippingNilMessages(t *testing.T) {
	doBatchTestCase(t, defaultTestConfig(), batchTestCase{
		in: []*sarama.ConsumerMessage{
			// normal message
			{
				Key:    []byte{},
				Value:  []byte("m1"),
				Offset: 1,
			},
			// nil message
			{
				Key:    []byte{},
				Value:  []byte{},
				Offset: 2,
			},
			// normal message
			{
				Key:    []byte{},
				Value:  []byte("m3"),
				Offset: 3,
			},
		},
		expMarks: []int64{1, 2, 3},
		expBatches: [][][]byte{
			{[]byte("m1")},
			{[]byte("m3")},
		},
	})

	doBatchTestCase(t, defaultTestConfig(), batchTestCase{
		in: []*sarama.ConsumerMessage{
			// nil message
			{
				Key:    []byte{},
				Value:  []byte{},
				Offset: 2,
			},
		},
		expMarks:   []int64{2},
		expBatches: [][][]byte{},
	})

	doBatchTestCase(
		t,
		defaultTestConfig(func(c *Config) {
			c.BatchMaxMessages = 2
			c.BatchInterval = 1 * time.Second
		}),
		batchTestCase{
			in: []*sarama.ConsumerMessage{
				// normal message
				{
					Key:    []byte{},
					Value:  []byte("m1"),
					Offset: 1,
				},
				// nil message
				{
					Key:    []byte{},
					Value:  []byte{},
					Offset: 2,
				},
			},
			expMarks: []int64{1, 2},
			expBatches: [][][]byte{
				{[]byte("m1")},
			},
		},
	)

	doBatchTestCase(
		t,
		defaultTestConfig(func(c *Config) {
			c.SkipNilMessages = false
		}),
		batchTestCase{
			in: []*sarama.ConsumerMessage{
				// normal message
				{
					Key:    []byte{},
					Value:  []byte("m1"),
					Offset: 1,
				},
				// nil message
				{
					Key:    []byte{},
					Value:  []byte{},
					Offset: 2,
				},
			},
			expMarks: []int64{1, 2},
			expBatches: [][][]byte{
				{[]byte("m1")},
				{[]byte{}},
			},
		},
	)
}

type testCase struct {
	in         []*sarama.ConsumerMessage
	expMarks   []int64
	expInRetry []simpleMsg
	expInDLQ   []simpleMsg
	expErr     error
}

type batchTestCase struct {
	in                 []*sarama.ConsumerMessage
	inEachMessageDelay time.Duration
	expBatches         [][][]byte
	expMarks           []int64
}

func doTestCase(t *testing.T, cfg Config, tc testCase) {
	svc := ServiceFn(func(ctx context.Context, msgs []BatchMessage) error {
		for _, msg := range msgs {
			switch {
			case bytes.HasPrefix(msg.Message(), []byte("ok!")):
				msg.MarkSuccess()
			case bytes.HasPrefix(msg.Message(), []byte("r!")):
				msg.MarkRetry(WrapErrorWithCode(fmt.Errorf("retry-err"), 1))
			case bytes.HasPrefix(msg.Message(), []byte("d!")):
				msg.MarkDLQ(WrapErrorWithCode(fmt.Errorf("dlq-err"), 2))
			case bytes.HasPrefix(msg.Message(), []byte("f!")):
				msg.MarkFatal(WrapErrorWithCode(fmt.Errorf("fatal-err"), 3))
			}
		}

		return nil
	})

	r := require.New(t)

	ctx := context.Background()

	cg := ktu.NewTestConsumerGroup(ctx, tc.in)
	tp := ktu.NewTestProducer()

	runner := new(cfg, nil, cg, tp)

	err := runner.Run(ctx, svc)

	if tc.expErr != nil {
		r.Error(err)
		r.EqualError(err, tc.expErr.Error())
	} else {
		r.ErrorIs(err, ktu.ErrAlreadyConsumed)
	}
	runner.Stop()

	r.Equal(tc.expMarks, cg.MarkedOffsets())

	requireEqualMessages(r, tc.expInRetry, tp.SentMessagesByTopic("retry"))
	requireEqualMessages(r, tc.expInDLQ, tp.SentMessagesByTopic("dlq"))
}

func doBatchTestCase(t *testing.T, cfg Config, tc batchTestCase) {
	r := require.New(t)

	recvdBatches := [][]BatchMessage{}
	svc := ServiceFn(func(ctx context.Context, msgs []BatchMessage) error {
		recvdBatches = append(recvdBatches, msgs)
		for _, msg := range msgs {
			msg.MarkSuccess()
		}
		return nil
	})

	ctx := context.Background()

	cg := ktu.NewTestConsumerGroup(
		ctx,
		tc.in,
		ktu.WithEachMessageDelay(tc.inEachMessageDelay),
	)
	tp := ktu.NewTestProducer()

	runner := new(cfg, nil, cg, tp)

	err := runner.Run(ctx, svc)
	r.ErrorIs(err, ktu.ErrAlreadyConsumed)
	runner.Stop()

	r.Len(recvdBatches, len(tc.expBatches))

	for i := range recvdBatches {
		r.Equal(len(tc.expBatches[i]), len(recvdBatches[i]))

		for j := range recvdBatches[i] {
			r.Equal(tc.expBatches[i][j], recvdBatches[i][j].Message())
		}
	}

	if tc.expMarks != nil {
		r.Equal(tc.expMarks, cg.MarkedOffsets())
	}
}

func TestRunnerDoesntWorkWithInvalidConfig(t *testing.T) {
	r := require.New(t)

	cfg := defaultTestConfig()
	cfg.KafkaAddrs = nil

	r.Error(cfg.Validate())

	_, err := New(cfg)
	r.Error(err, "at least one kafka addr must be provided")
}

func TestErrorsWrapping(t *testing.T) {
	r := require.New(t)

	err := fmt.Errorf("e1")
	werr := WrapErrorWithCode(err, 2)
	ksrErr, ok := werr.(Error)
	r.True(ok)
	r.Equal("e1", ksrErr.Error())
	r.Equal(2, ksrErr.Code())

	// wrapping nil
	werr = WrapErrorWithCode(nil, 2)
	r.Nil(werr)
}

type simpleMsg struct {
	Headers []sarama.RecordHeader
	Key     []byte
	Value   []byte
}

func requireEqualMessages(r *require.Assertions, sms []simpleMsg, pms []*sarama.ProducerMessage) {
	r.Equal(len(sms), len(pms))
	for i := 0; i < len(sms); i++ {
		r.Equal(sms[i].Key, toBytes(pms[i].Key))
		r.Equal(sms[i].Value, toBytes(pms[i].Value))
		r.Equal(sms[i].Headers, pms[i].Headers)
	}
}

func toBytes(e sarama.Encoder) []byte {
	bs, err := e.Encode()
	if err != nil {
		panic(err)
	}
	return bs
}

func retryInfoToBytes(ri *RetryInfo) []byte {
	bs, err := json.Marshal(ri)
	if err != nil {
		panic(err)
	}

	return bs
}

func lastHeader(key []byte, headers []sarama.RecordHeader) []byte {
	for i := len(headers) - 1; i >= 0; i-- {
		if bytes.Equal(key, headers[i].Key) {
			return headers[i].Value
		}
	}
	return nil
}
