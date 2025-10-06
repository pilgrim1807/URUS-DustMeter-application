package time_helpers

import "time"

// Window определяет временное окно с размером и смещением.
type Window struct {
    Size   time.Duration
    Offset time.Duration
}

