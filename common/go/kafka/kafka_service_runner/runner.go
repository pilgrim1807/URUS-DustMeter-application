package kafka_service_runner

import (
	"context"
	"fmt"
	"time"

	"github.com/Shopify/sarama"
	log "github.com/sirupsen/logrus"
)

type KafkaMessage = []byte

type Service interface {
	Process(context.Context, []BatchMessage) error
}

type ServiceFn func(context.Context, []BatchMessage) error

func (fn ServiceFn) Process(ctx context.Context, data []BatchMessage) error {
	return fn(ctx, data)
}

type Error interface {
	// Kind() ErrorKind
	Code() int
	error
}

type ErrorKind int

const (
	FatalError ErrorKind = iota
	RetryableError
	NonretryalbleError
)

type Runner struct {
	cfg Config
	cg  sarama.ConsumerGroup
	pr  sarama.SyncProducer
	cl  sarama.Client
	mx  *metrics
}

// NewKafkaConfig ...
func NewKafkaConfig(serviceName string, startFromNewest bool) *sarama.Config {
	config := sarama.NewConfig()

	config.Version = sarama.V2_1_0_0
	config.ClientID = "ksr-" + serviceName

	// TODO: write a test for it
	if startFromNewest {
		config.Consumer.Offsets.Initial = sarama.OffsetNewest
	} else {
		config.Consumer.Offsets.Initial = sarama.OffsetOldest
	}

	config.Producer.Return.Errors = true
	config.Producer.Return.Successes = true
	config.Producer.RequiredAcks = sarama.WaitForAll

	config.Consumer.Return.Errors = true

	// NB: for further possible batch optimizations see config.Consumer.Fetch

	return config
}

// New ...
func New(cfg Config) (*Runner, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	kconfig := NewKafkaConfig(cfg.ServiceName, cfg.StartFromNewest)

	client, err := sarama.NewClient(cfg.KafkaAddrs, kconfig)
	if err != nil {
		return nil, err
	}

	return NewWithClient(client, cfg)
}

// NewWithClient ...
func NewWithClient(cli sarama.Client, cfg Config) (*Runner, error) {
	cg, err := sarama.NewConsumerGroupFromClient(cfg.ConsumerGroupID, cli)
	if err != nil {
		return nil, err
	}

	go func() {
		for err := range cg.Errors() {
			log.Errorf("[KSR] kafka consumer group error: %v", err)
		}
	}()

	pr, err := sarama.NewSyncProducerFromClient(cli)
	if err != nil {
		return nil, err
	}

	return new(cfg, cli, cg, pr), nil
}

func new(cfg Config, client sarama.Client, cg sarama.ConsumerGroup, pr sarama.SyncProducer) *Runner {
	return &Runner{
		cfg: cfg,
		cg:  cg,
		pr:  pr,
		cl:  client,
		mx:  newMectrics(),
	}
}

// Run starts consuming with the underlying Kafka's ConsumerGroup
// and returns when Consume() returns.
// NB: It may return not only when something bad (like an error) happens.
// For example, consumer group rebalancing causes it to return as well.
// In that case it will return with a nil error.
func (r *Runner) Run(ctx context.Context, svc Service) error {
	hndl := &cgHandler{
		svc: svc,
		r:   r,
	}
	for {
		// `Consume` should be called inside an infinite loop, when a
		// server-side rebalance happens, the consumer session will need to be
		// recreated to get the new claims

		log.Infof("[KSR] starting consumption")

		err := r.cg.Consume(ctx, r.cfg.TopicIn, hndl)
		if err != nil {
			return err
		}

		// check if context was cancelled, signaling that the consumer should stop
		if ctx.Err() != nil {
			log.Infof("[KSR] context cancelled, no more consumption attempts")
			return nil
		}
	}
}

func (r *Runner) Stop() error {
	r.mx.unregister()
	return r.cg.Close()
}

type cgHandler struct {
	r   *Runner
	svc Service
}

func (h *cgHandler) Setup(sess sarama.ConsumerGroupSession) error {
	log.Infof("[KSR] (cgHandler.Setup)")
	return nil
}

func (h *cgHandler) Cleanup(sess sarama.ConsumerGroupSession) error {
	log.Infof("[KSR] (cgHandler.Cleanup)")
	return nil
}

func delayMessages(ctx context.Context, in <-chan *sarama.ConsumerMessage, delay time.Duration) <-chan *sarama.ConsumerMessage {
	out := make(chan *sarama.ConsumerMessage)
	go func() {
		defer close(out)

		for msg := range in {
			toSleep := time.Until(msg.Timestamp.Add(delay))
			if toSleep > 0 {
				log.Infof("[KSR] sleeping %v before processing msg...", toSleep)

				select {
				case <-ctx.Done():
					log.Infof("[KSR] session context became done during sleep, returning")
					return

				case <-time.After(toSleep):
					out <- msg
				}
			} else {
				out <- msg
			}
		}
	}()
	return out
}

func (h *cgHandler) ConsumeClaim(sess sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	log.Infof("[KSR] (cgHandler.ConsumeClaim) topic: %v/%v init offset:%v", claim.Topic(), claim.Partition(), claim.InitialOffset())

	bulkHandler := func(msgs []*sarama.ConsumerMessage) error {
		log.Debugf("[KSR] (%v/%v) processing batch of %v msgs", claim.Topic(), claim.Partition(), len(msgs))

		h.r.mx.observeBatchSize(len(msgs))

		bmsgsToProcess, allBmsgs := newBatchWithSkips(msgs, func(m *sarama.ConsumerMessage) bool {
			if h.r.cfg.SkipNilMessages {
				if len(m.Key) == 0 && len(m.Value) == 0 {
					return true
				}
			}

			return false
		})

		if len(bmsgsToProcess) > 0 {
			err := h.svc.Process(sess.Context(), bmsgsToProcess)
			if err != nil {
				h.r.mx.observeFatalError(err)
				return err
			}
		}

		// handle results
		for _, bm := range allBmsgs {
			bm1 := bm.(*batchMessage)

			err := h.processResult(sess.Context(), bm1)
			if err != nil {
				h.r.mx.observeFatalError(err)
				return err
			}

			if !h.r.cfg.NoAcksMode {
				sess.MarkMessage(bm1.msg, "")
			}

			h.r.mx.observeBatchMessageResult(bm1)
		}

		return nil
	}

	var msgsc <-chan *sarama.ConsumerMessage
	if h.r.cfg.ProcessingDelay > 0 {
		msgsc = delayMessages(sess.Context(), claim.Messages(), h.r.cfg.ProcessingDelay)
	} else {
		msgsc = claim.Messages()
	}

	return BatchMessages(
		msgsc,
		bulkHandler,
		h.r.cfg.BatchInterval,
		h.r.cfg.BatchMaxMessages,
	)
}

func (h *cgHandler) processResult(ctx context.Context, bm *batchMessage) (err error) {
	switch bm.mark {
	case BatchResultSuccess:
		// ack and move on
	case BatchResultRetry:
		if !h.r.cfg.AllowRetries {
			err = fmt.Errorf("misconfiguration: retry is used while AllowRetries is disabled")
			break
		}
		// route retry and move on if succeeded
		err = h.sendTo(ctx, h.r.cfg.TopicRetry, bm.msg, bm.err)
	case BatchResultDLQ:
		if !h.r.cfg.AllowDLQ {
			err = fmt.Errorf("misconfiguration: retry is used while AllowDLQ is disabled")
			break
		}
		// route to DLQ and move on if succeeded
		err = h.sendTo(ctx, h.r.cfg.TopicDLQ, bm.msg, bm.err)
	case BatchResultFatal:
		// fatal, should stop
		err = bm.err
	case BatchResultUnknown:
		if !h.r.cfg.NoAcksMode {
			// service forgot forgot to ack
			// it's fatal, stop
			err = fmt.Errorf("service forgot to ack message #%v in bulk", bm.n)
		}
	case BatchResultSkip:
		// do nothing
	default:
		// god help us
		err = fmt.Errorf("service acked message #%v in bulk with an unknown ack type: %v", bm.n, bm.mark)
	}

	return
}

func (h *cgHandler) sendTo(ctx context.Context, topic string, msg *sarama.ConsumerMessage, procErr error) error {
	rerr, ok := procErr.(Error)
	var svcErr ServiceError
	if ok {
		svcErr = ServiceError{
			Code:    rerr.Code(),
			Message: rerr.Error(),
		}
	} else {
		svcErr = ServiceError{
			Code:    0,
			Message: procErr.Error(),
		}
	}

	log.Infof("[KSR] routing failed message: offset=%v dstTopic='%v'", msg.Offset, topic)

	_, _, err := h.r.pr.SendMessage(&sarama.ProducerMessage{
		Topic: topic,

		Key:   sarama.ByteEncoder(msg.Key),
		Value: sarama.ByteEncoder(msg.Value),

		Headers: updateRetryInfoHeader(msg.Headers, svcErr),
	})

	return err
}

type errWrap struct {
	cause error
	code  int
}

func (ew *errWrap) Error() string {
	return ew.cause.Error()
}

func (ew *errWrap) Code() int {
	return ew.code
}

func WrapErrorWithCode(err error, code int) error {
	if err == nil {
		return nil
	}

	return &errWrap{
		cause: err,
		// kind:  kind,
		code: code,
	}
}
