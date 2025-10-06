package test_utils

import ksr "urus.city/common/go/kafka/kafka_service_runner"

// TestBatchMessage is an implementation of ksr.BatchMessage useful for testing
type TestBatchMessage struct {
	data []byte
	mark ksr.BatchResult
	err  error
}

// Message ...
func (bm *TestBatchMessage) Message() []byte {
	return bm.data
}

// MarkSuccess ...
func (bm *TestBatchMessage) MarkSuccess() {
	bm.mark = ksr.BatchResultSuccess
}

// MarkRetry ...
func (bm *TestBatchMessage) MarkRetry(e error) {
	bm.mark = ksr.BatchResultRetry
	bm.err = e
}

// MarkDLQ ...
func (bm *TestBatchMessage) MarkDLQ(e error) {
	bm.mark = ksr.BatchResultDLQ
	bm.err = e
}

// MarkFatal ...
func (bm *TestBatchMessage) MarkFatal(e error) {
	bm.mark = ksr.BatchResultFatal
	bm.err = e
}

// GetMark ...
func (bm *TestBatchMessage) GetMark() ksr.BatchResult {
	return bm.mark
}

// GetError ...
func (bm *TestBatchMessage) GetError() error {
	return bm.err
}

// NewTestBatchMessage constructs a new TestBatchMessage
func NewTestBatchMessage(data []byte) *TestBatchMessage {
	return &TestBatchMessage{
		data: data,
	}
}
