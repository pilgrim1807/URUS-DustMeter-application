// Package kv provides a collection of abstractions representing an interface
// for a simple KV database.
package kv

import (
	"bytes"
	"errors"
	"time"
)

type (
	// Key type alias to make it easier if we switch to strings for example.
	Key = []byte
	// Value type alias to make it easier if we switch to strings for example.
	Value = []byte
	// UnixTimestamp is UNIX timestamp in seconds. Used for 'expires at'.
	UnixTimestamp = uint64
)

// ErrNotFound is returned when the requested key is not present in the DB.
var ErrNotFound = errors.New("key not found")

// Entry represents a database entry.
type Entry struct {
	Key       Key
	Value     Value
	ExpiresAt UnixTimestamp
}

// Database represents a KV database.
type Database interface {
	// Update executes a function in the context of a read-write transaction.
	Update(func(RWTransaction) error) error
	// Update executes a function in the context of a read-only transaction.
	View(func(ReadTransaction) error) error
	// GetSequence returns a sequence object which can be used to generate
	// durable, monotonically increasing sequence of integers.
	//
	// `bandwidth` specifies the amount of preallocated integers (used by some
	//	backends as an optimization).
	GetSequence(key Key, bandwidth int) (Sequence, error)
}

// Sequence generates durable, monotonically increasing sequence of integers.
type Sequence interface {
	// Next returns the next number from the sequence. It must accept nil as
	// the transaction argument.
	//
	// Some implementations will make use of the passed transaction, some
	// will just ignore it. If an implementation needs a transaction and this
	// method is called with `nil`, most likely the implementation will create
	// a transaction on it's own. And because of this it's very important
	// that if you already are in a transaction, pass the transaction object to
	// `Next` to avoid deadlocks and other nasty stuff (caused by a transaction
	// inside another transaction).
	Next(RWTransaction) (uint64, error)
	// Release must be called to not waste integers in some backends.
	Release() error
}

// RWTransaction represents a read-write transaction.
type RWTransaction interface {
	ReadTransaction

	Set(*Entry) error
	Delete(Key) error
}

// ReadTransaction represents a read-only transaction.
type ReadTransaction interface {
	Get(Key) (*Entry, error)
	// ScanFromPrefix calls iter's `HandleNext`` with all k-v pairs,
	// whose is key >= prefix. It stops when `HandleNext` returns `false` or
	// a non-nil error.
	// The k-v pairs are ordered by key.
	ScanFromPrefix(prefix Key, iter ScanIterator) error
}

// ScanIterator is passed to `ReadTransaction::ScanFromPrefix`.
// Its `HandleNext` method keeps being called with entities until it returns
// `false` or a non-nil error.
type ScanIterator interface {
	HandleNext(*Entry) (bool, error)
}

// ScanIteratorFunc ...
type ScanIteratorFunc func(*Entry) (bool, error)

// HandleNext ...
func (f ScanIteratorFunc) HandleNext(e *Entry) (bool, error) {
	return f(e)
}

// ValidPrefix ...
func ValidPrefix(key, prefix Key) bool {
	return bytes.HasPrefix(key, prefix)
}

// KeysEqual ...
func KeysEqual(k1, k2 Key) bool {
	return bytes.Equal(k1, k2)
}

// NewEntry creates a new entry without expiration.
func NewEntry[K, V []byte | string](k K, v V) *Entry {
	return &Entry{
		Key:   []byte(k),
		Value: []byte(v),
	}
}

// WithExpiresAt adds expiration to an entry.
func (e *Entry) WithExpiresAt(ts UnixTimestamp) *Entry {
	clone := *e
	clone.ExpiresAt = ts
	return &clone
}

// UnixTSFromTime is a convenience function for constructing 'expires at'
// timestamps.
func UnixTSFromTime(t time.Time) UnixTimestamp {
	return uint64(t.Unix())
}
