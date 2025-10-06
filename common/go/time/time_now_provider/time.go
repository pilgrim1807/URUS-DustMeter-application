package time_now_provider

import "time"

var _ TimeNowProvider = (*timeImp)(nil)

type timeImp struct{}

// New ...
func New() TimeNowProvider {
	return &timeImp{}
}

func (ti *timeImp) Now() time.Time {
	return time.Now()
}
