package healthchecks

// Combine allows to use multiple check functions in order
// to make complex checks in trivial way
func Combine(fns ...func() bool) func() bool {
	return func() bool {
		for _, fn := range fns {
			if !fn() {
				return false
			}
		}
		return true
	}
}
