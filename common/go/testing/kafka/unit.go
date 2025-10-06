package kafka

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/Shopify/sarama"
)

// ErrAlreadyConsumed is returned by `TestConsumerGroup.Consume()` if you call
// it more than once and you've already consumed messages by calling
// `Messages()` on the claim during one of the previous runs. It's a useful
// hack to make testing of the commonly used consumption loop easier (it
// provides a way to tell that we need to stop looping with an expected error).
var ErrAlreadyConsumed = errors.New("already consumed all test messages")

// TestConsumerGroupOptions ...
type TestConsumerGroupOptions struct {
	eachMessageDelay time.Duration
	consumedCallback func()
}

// TestConsumerGroupOption ...
type TestConsumerGroupOption = func(*TestConsumerGroupOptions)

// WithEachMessageDelay ...
func WithEachMessageDelay(delay time.Duration) TestConsumerGroupOption {
	return func(opts *TestConsumerGroupOptions) {
		opts.eachMessageDelay = delay
	}
}

// WithConsumedCallback function to be called when all the supplied test messages are fed into the channel
func WithConsumedCallback(cb func()) TestConsumerGroupOption {
	return func(opts *TestConsumerGroupOptions) {
		opts.consumedCallback = cb
	}
}

// NewTestConsumerGroupOptions ...
func NewTestConsumerGroupOptions(options ...TestConsumerGroupOption) *TestConsumerGroupOptions {
	opts := &TestConsumerGroupOptions{}

	for _, o := range options {
		o(opts)
	}

	return opts
}

// TestConsumerGroup ...
type TestConsumerGroup struct {
	m               *sync.Mutex
	marks           []int64
	msgs            []*sarama.ConsumerMessage
	sessionCtx      context.Context
	errorsCtx       context.Context
	cancelErrorsCtx func()
	isConsumed      bool

	options *TestConsumerGroupOptions
}

// NewTestConsumerGroup ...
func NewTestConsumerGroup(sessionCtx context.Context, msgs []*sarama.ConsumerMessage, options ...TestConsumerGroupOption) *TestConsumerGroup {
	eCtx, eCtxCancel := context.WithCancel(sessionCtx)
	return &TestConsumerGroup{
		m:               &sync.Mutex{},
		msgs:            msgs,
		marks:           []int64{},
		sessionCtx:      sessionCtx,
		errorsCtx:       eCtx,
		cancelErrorsCtx: eCtxCancel,
		options:         NewTestConsumerGroupOptions(options...),
	}
}

// Consume ...
func (cg *TestConsumerGroup) Consume(ctx context.Context, topics []string, handler sarama.ConsumerGroupHandler) error {
	cg.m.Lock()
	isConsumed := cg.isConsumed
	cg.m.Unlock()

	if isConsumed {
		return ErrAlreadyConsumed
	}

	err := handler.ConsumeClaim(&mySess{ctx: cg.sessionCtx, cg: cg}, &testClaim{
		cg: cg,
	})

	return err
}

// Errors ...
func (cg *TestConsumerGroup) Errors() <-chan error {
	ch := make(chan error)
	go func() {
		<-cg.errorsCtx.Done()
		close(ch)
	}()
	return ch
}

// Close ...
func (cg *TestConsumerGroup) Close() error {
	return nil
}

// MarkedOffsets ...
func (cg *TestConsumerGroup) MarkedOffsets() []int64 {
	cg.m.Lock()
	defer cg.m.Unlock()

	return cg.marks
}

// Pause ...
func (cg *TestConsumerGroup) Pause(map[string][]int32) {
	panic("Pause is not implemented in the mock")
}

// Resume ...
func (cg *TestConsumerGroup) Resume(map[string][]int32) {
	panic("Resume is not implemented in the mock")
}

// PauseAll ...
func (cg *TestConsumerGroup) PauseAll() {
	panic("PauseAll is not implemented in the mock")
}

// ResumeAll ...
func (cg *TestConsumerGroup) ResumeAll() {
	panic("ResumeAll is not implemented in the mock")
}

func (cg *TestConsumerGroup) markMessage(msg *sarama.ConsumerMessage, metadata string) {
	cg.m.Lock()
	defer cg.m.Unlock()

	cg.marks = append(cg.marks, msg.Offset)
}

func (cg *TestConsumerGroup) markAsConsumed() {
	cg.m.Lock()
	defer cg.m.Unlock()

	cg.isConsumed = true
	cg.cancelErrorsCtx()
}

type mySess struct {
	cg  *TestConsumerGroup
	ctx context.Context
}

func (s *mySess) Claims() map[string][]int32 {
	panic("Claims")
}

func (s *mySess) MemberID() string {
	panic("MemberID")
}

func (s *mySess) GenerationID() int32 {
	panic("GenerationID")
}

func (s *mySess) MarkOffset(topic string, partition int32, offset int64, metadata string) {
	panic("MarkOffset")
}

func (s *mySess) ResetOffset(topic string, partition int32, offset int64, metadata string) {
	panic("ResetOffset")
}

func (s *mySess) Commit() {
	panic("Commit")
}

func (s *mySess) MarkMessage(msg *sarama.ConsumerMessage, metadata string) {
	s.cg.markMessage(msg, metadata)
}

func (s *mySess) Context() context.Context {
	return s.ctx
}

type testClaim struct {
	cg *TestConsumerGroup
}

func (c *testClaim) Topic() string {
	return "TestTopic"
}

func (c *testClaim) Partition() int32 {
	return 0
}

func (c *testClaim) InitialOffset() int64 {
	return 12345
}

func (c *testClaim) HighWaterMarkOffset() int64 {
	return int64(len(c.cg.msgs) + int(c.InitialOffset()))
}

func (c *testClaim) Messages() <-chan *sarama.ConsumerMessage {
	msgsc := make(chan *sarama.ConsumerMessage, len(c.cg.msgs))
	go func() {
		for _, m := range c.cg.msgs {
			time.Sleep(c.cg.options.eachMessageDelay)
			msgsc <- m
		}
		close(msgsc)
		c.cg.markAsConsumed()

		if c.cg.options.consumedCallback != nil {
			c.cg.options.consumedCallback()
		}
	}()
	return msgsc
}

type TestProducer struct {
	m           *sync.Mutex
	msgs        []*sarama.ProducerMessage
	msgsByTopic map[string][]*sarama.ProducerMessage
}

func NewTestProducer() *TestProducer {
	return &TestProducer{
		m:           &sync.Mutex{},
		msgsByTopic: make(map[string][]*sarama.ProducerMessage),
	}
}

func (p *TestProducer) SentMessages() []*sarama.ProducerMessage {
	p.m.Lock()
	defer p.m.Unlock()

	return p.msgs
}

func (p *TestProducer) SentMessagesByTopic(topicName string) []*sarama.ProducerMessage {
	p.m.Lock()
	defer p.m.Unlock()

	return p.msgsByTopic[topicName]
}

func (p *TestProducer) SendMessage(msg *sarama.ProducerMessage) (partition int32, offset int64, err error) {
	p.m.Lock()
	defer p.m.Unlock()

	p.msgs = append(p.msgs, msg)
	p.msgsByTopic[msg.Topic] = append(p.msgsByTopic[msg.Topic], msg)

	return 0, 0, nil
}

func (p *TestProducer) SendMessages(msgs []*sarama.ProducerMessage) error {
	for _, msg := range msgs {
		if _, _, err := p.SendMessage(msg); err != nil {
			return err
		}
	}

	return nil
}

func (p *TestProducer) Close() error {
	return nil
}
