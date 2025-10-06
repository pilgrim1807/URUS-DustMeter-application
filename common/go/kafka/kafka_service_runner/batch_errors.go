package kafka_service_runner

import (
	"github.com/Shopify/sarama"
)

type BatchMessage interface {
	Message() []byte
	Marker
}

type Marker interface {
	MarkSuccess()
	MarkRetry(error)
	MarkDLQ(error)
	MarkFatal(error)
}

type MassMarker struct {
	Messages []BatchMessage
}

// BatchResult is a batch message processing result code (used for the post-process routing)
type BatchResult int

const (
	// BatchResultUnknown is the default message status, the service must overwrite it
	BatchResultUnknown BatchResult = iota
	// BatchResultSuccess message processed successfully, no subsequent routing needed
	BatchResultSuccess
	// BatchResultRetry message will be routed to the Retry queue (if retries allowed)
	BatchResultRetry
	// BatchResultDLQ message will be routed to the DQL queue (if DLQing allowed)
	BatchResultDLQ
	// BatchResultFatal service can't make any progress, stop
	BatchResultFatal
	// BatchResultSkip message considered skippable for some reason
	BatchResultSkip
)

type batchMessage struct {
	msg  *sarama.ConsumerMessage
	mark BatchResult
	err  error
	n    int
}

func (bm *batchMessage) Message() []byte {
	return bm.msg.Value
}

func (bm *batchMessage) MarkSuccess() {
	bm.mark = BatchResultSuccess
}

func (bm *batchMessage) MarkRetry(e error) {
	bm.mark = BatchResultRetry
	bm.err = e
}

func (bm *batchMessage) MarkDLQ(e error) {
	bm.mark = BatchResultDLQ
	bm.err = e
}

func (bm *batchMessage) MarkFatal(e error) {
	bm.mark = BatchResultFatal
	bm.err = e
}

func (bm *batchMessage) MarkSkip() {
	bm.mark = BatchResultSkip
}

func batchMessageFromMessage(m *sarama.ConsumerMessage, n int) *batchMessage {
	return &batchMessage{
		msg:  m,
		mark: BatchResultUnknown,
		n:    n,
	}
}

func NewMassMarker(msgs []BatchMessage) *MassMarker {
	return &MassMarker{
		Messages: msgs,
	}
}

func (mm *MassMarker) MarkSuccess() {
	for _, m := range mm.Messages {
		m.MarkSuccess()
	}
}

func (mm *MassMarker) MarkRetry(e error) {
	for _, m := range mm.Messages {
		m.MarkRetry(e)
	}
}

func (mm *MassMarker) MarkDLQ(e error) {
	for _, m := range mm.Messages {
		m.MarkDLQ(e)
	}
}

func (mm *MassMarker) MarkFatal(e error) {
	for _, m := range mm.Messages {
		m.MarkFatal(e)
	}
}
