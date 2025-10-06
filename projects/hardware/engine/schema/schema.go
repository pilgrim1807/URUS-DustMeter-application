// Package schema provides a collection of types and utilities
// for working with data schema – basically, a list of data channel
// identifiers.
package schema

// Channel represents a data channel identifier.
// For now, it's just a string.
type Channel = string

// SyncGroup represents a sync group identifier.
// For now, it's just a string.
type SyncGroup = string

// ChannelWithSyncGroups represents a data channel identifier
// along with its "sync groups" information.
// It's used to determine whether given channels are in-sync or not
// (it may or may not be required by a particular operation).
type ChannelWithSyncGroups struct {
	Channel Channel
	Groups  []SyncGroup
}
