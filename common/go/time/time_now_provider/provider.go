package time_now_provider

import "time"

// TimeNowProvider ...
type TimeNowProvider interface {
	Now() time.Time
}
