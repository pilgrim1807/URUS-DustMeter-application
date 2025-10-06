package tasks

// MakeN is used to conveniently construct N tasks
func MakeN(n int, f func(i int) Task) []Task {
	tsks := make([]Task, 0, n)
	for i := 0; i < n; i++ {
		tsks = append(tsks, f(i))
	}
	return tsks
}
