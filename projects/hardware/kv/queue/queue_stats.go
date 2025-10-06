package queue

import (
	"fmt"
	"time"

	"github.com/pkg/errors"
)

// Stats contains some statistics about a queue.
type Stats struct {
	// NumMessages is the queue size.
	NumMessages int
	// Head is the first message info.
	Head MessageInfo
	// Head is the last message info.
	Tail MessageInfo

	// CurAttempt is the current processing attempt number.
	// If it is > 0, then `PrevAttemptErr` contains the reason.
	CurAttempt int
	// PrevAttemptErr is an error ecnountered during previous attempt (if any).
	PrevAttemptErr error
}

// String ...
func (s Stats) String() string {
	return fmt.Sprintf(
		"num_messages=%v; attempt=%v; prev_error=%v; head=(%v); tail=(%v)",
		s.NumMessages, s.CurAttempt, s.PrevAttemptErr, s.Head, s.Tail,
	)
}

// MessageInfo contains useful meta information from a queue message.
type MessageInfo struct {
	// CreatedAt is the time when the message was enqueued.
	CreatedAt time.Time
	// ExpiresAt is the time when message will be deleted from the queue
	// (via TTL).
	ExpiresAt time.Time
}

// String ...
func (s MessageInfo) String() string {
	return fmt.Sprintf(
		"created_at=%v; expires_at=%v",
		s.CreatedAt.Format(time.RFC3339),
		s.ExpiresAt.Format(time.RFC3339),
	)
}

// GetStats calculates queue stats. NB: it scans all messages in the queue.
func (q *Queue[T]) GetStats() (Stats, error) {
	q.lock.Lock()
	defer q.lock.Unlock()

	stats := Stats{
		CurAttempt:     q.curAttemptNo,
		PrevAttemptErr: q.curAttempErr,
	}

	i := 0
	err := q.scanMessages(false, func(msg Message[T]) (bool, error) {
		if i == 0 {
			stats.Head = MessageInfo{
				CreatedAt: msg.CreatedAt,
				ExpiresAt: msg.ExpiresAt,
			}
		}

		stats.Tail = MessageInfo{
			CreatedAt: msg.CreatedAt,
			ExpiresAt: msg.ExpiresAt,
		}

		i++

		return true, nil
	})
	if err != nil {
		return Stats{}, errors.Wrapf(err, "scan messages")
	}

	stats.NumMessages = i

	return stats, nil
}
