package client

import "fmt"

// ServerConfigChangedError is an error returned by all Client's request
// methods when they're being invoked after a config change has been
// detected. If you see this error, the client is unusable.
type ServerConfigChangedError ServerConfigChangeEvent

// Error ...
func (e ServerConfigChangedError) Error() string {
	return fmt.Sprintf("server config changed: {%v}", ServerConfigChangeEvent(e))
}
